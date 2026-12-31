#include "wav.h"

#include <stdio.h>
#include <string.h>
#include <unistd.h>

static void put_u16(uint8_t *p, uint16_t v)
{
    p[0] = v & 0xff;
    p[1] = v >> 8;
}

static void put_u32(uint8_t *p, uint32_t v)
{
    put_u16(p, v & 0xffff);
    put_u16(p + 2, v >> 16);
}

void wav_header(uint8_t out[WAV_HEADER_BYTES], uint32_t data_bytes)
{
    memcpy(out, "RIFF", 4);
    put_u32(out + 4, 36 + data_bytes);
    memcpy(out + 8, "WAVEfmt ", 8);
    put_u32(out + 16, 16);
    put_u16(out + 20, 1); /* PCM */
    put_u16(out + 22, 1); /* mono */
    put_u32(out + 24, WAV_SAMPLE_RATE);
    put_u32(out + 28, WAV_BYTES_PER_SECOND);
    put_u16(out + 32, 2);
    put_u16(out + 34, 16);
    memcpy(out + 36, "data", 4);
    put_u32(out + 40, data_bytes);
}

uint32_t wav_data_bytes(long file_size)
{
    if (file_size <= WAV_HEADER_BYTES) {
        return 0;
    }
    return (uint32_t)(file_size - WAV_HEADER_BYTES) & ~1u;
}

wav_repair_result_t wav_repair(const char *path)
{
    FILE *f = fopen(path, "r+b");
    if (!f) {
        return WAV_IO_ERROR;
    }

    wav_repair_result_t result = WAV_IO_ERROR;
    long size = fseek(f, 0, SEEK_END) == 0 ? ftell(f) : -1;
    if (size >= 0) {
        uint32_t data = wav_data_bytes(size);
        if (data == 0) {
            result = WAV_NO_AUDIO;
        } else {
            uint8_t header[WAV_HEADER_BYTES];
            wav_header(header, data);
            if (fseek(f, 0, SEEK_SET) == 0 && fwrite(header, 1, sizeof header, f) == sizeof header &&
                fflush(f) == 0 && fsync(fileno(f)) == 0) {
                result = WAV_REPAIRED;
            }
        }
    }
    if (fclose(f) != 0) {
        result = WAV_IO_ERROR;
    }
    return result;
}
