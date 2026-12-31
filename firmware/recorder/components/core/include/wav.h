#pragma once

#include <stdbool.h>
#include <stdint.h>

#define WAV_SAMPLE_RATE 16000
#define WAV_BYTES_PER_SECOND (WAV_SAMPLE_RATE * 2)
#define WAV_HEADER_BYTES 44

void wav_header(uint8_t out[WAV_HEADER_BYTES], uint32_t data_bytes);

/* Audio bytes a file of this size holds, counting whole samples only. */
uint32_t wav_data_bytes(long file_size);

typedef enum {
    WAV_REPAIRED,
    WAV_NO_AUDIO, /* too short to hold a single sample */
    WAV_IO_ERROR,
} wav_repair_result_t;

/* Rewrites the header to match the file's size. The audio is not touched. */
wav_repair_result_t wav_repair(const char *path);
