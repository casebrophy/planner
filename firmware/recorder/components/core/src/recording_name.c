#include "recording_name.h"

#include <stdio.h>
#include <string.h>

void uuid_format(const uint8_t random[16], char out[UUID_CHARS + 1])
{
    static const char hex[] = "0123456789abcdef";
    char *p = out;
    for (int i = 0; i < 16; i++) {
        uint8_t byte = random[i];
        if (i == 6) {
            byte = (byte & 0x0f) | 0x40;
        } else if (i == 8) {
            byte = (byte & 0x3f) | 0x80;
        }
        if (i == 4 || i == 6 || i == 8 || i == 10) {
            *p++ = '-';
        }
        *p++ = hex[byte >> 4];
        *p++ = hex[byte & 0x0f];
    }
    *p = '\0';
}

void name_make(char out[NAME_MAX_BYTES], time_t now, const char *uuid, const char *ext)
{
    char stamp[NAME_STAMP_CHARS + 1] = "00000000T000000Z";
    struct tm tm;
    if (now >= CLOCK_SET_AFTER && gmtime_r(&now, &tm)) {
        strftime(stamp, sizeof stamp, "%Y%m%dT%H%M%SZ", &tm);
    }
    snprintf(out, NAME_MAX_BYTES, "%s_%.*s%s", stamp, UUID_CHARS, uuid, ext);
}

static bool is_hex(char c)
{
    return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f');
}

bool name_matches(const char *name, const char *ext)
{
    /* 'd' a digit, 'x' lower case hex, anything else itself */
    static const char shape[] =
        "ddddddddTddddddZ_xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx";

    if (strlen(name) != NAME_STEM_CHARS + strlen(ext) || strcmp(name + NAME_STEM_CHARS, ext) != 0) {
        return false;
    }
    for (int i = 0; i < NAME_STEM_CHARS; i++) {
        char c = name[i];
        bool ok = shape[i] == 'd'   ? (c >= '0' && c <= '9')
                  : shape[i] == 'x' ? is_hex(c)
                                    : c == shape[i];
        if (!ok) {
            return false;
        }
    }
    return true;
}

void name_uuid(const char *name, char out[UUID_CHARS + 1])
{
    memcpy(out, name + NAME_STAMP_CHARS + 1, UUID_CHARS);
    out[UUID_CHARS] = '\0';
}

bool name_recorded_at(const char *name, char out[21])
{
    if (strncmp(name, "00000000", 8) == 0) {
        return false;
    }
    snprintf(out, 21, "%.4s-%.2s-%.2sT%.2s:%.2s:%.2sZ", name, name + 4, name + 6, name + 9,
             name + 11, name + 13);
    return true;
}
