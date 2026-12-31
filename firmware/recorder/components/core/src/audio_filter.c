#include "audio_filter.h"

void audio_filter(audio_filter_t *f, int16_t *samples, size_t count, int gain)
{
    for (size_t i = 0; i < count; i++) {
        int32_t in = samples[i];
        /* y[n] = x[n] - x[n-1] + 255/256 y[n-1], a cut-off near 10 Hz */
        int64_t out = (int64_t)(in - f->previous_in) * 256 + (int64_t)f->previous_out * 255 / 256;
        if (out > INT16_MAX * 256) {
            out = INT16_MAX * 256;
        } else if (out < INT16_MIN * 256) {
            out = INT16_MIN * 256;
        }
        f->previous_in = in;
        f->previous_out = (int32_t)out;

        int32_t amplified = (int32_t)(out / 256) * gain;
        samples[i] = amplified > INT16_MAX   ? INT16_MAX
                     : amplified < INT16_MIN ? INT16_MIN
                                             : (int16_t)amplified;
    }
}
