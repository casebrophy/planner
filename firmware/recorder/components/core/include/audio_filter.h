#pragma once

#include <stddef.h>
#include <stdint.h>

/* The ESP32-S3 has no high-pass filter for PDM input, and the raw signal is
 * quiet with a constant offset. This removes the offset and applies gain. */
typedef struct {
    int32_t previous_in;
    int32_t previous_out; /* scaled by 256 */
} audio_filter_t;

void audio_filter(audio_filter_t *f, int16_t *samples, size_t count, int gain);
