#include "ui.h"

void button_init(button_t *b, bool pressed_now)
{
    b->stable = pressed_now;
    b->candidate = pressed_now;
    b->since = 0;
}

bool button_update(button_t *b, bool pressed, uint32_t now_ms)
{
    if (pressed != b->candidate) {
        b->candidate = pressed;
        b->since = now_ms;
    }
    if (b->candidate != b->stable && now_ms - b->since >= BUTTON_DEBOUNCE_MS) {
        b->stable = b->candidate;
        return b->stable;
    }
    return false;
}

bool led_is_on(led_pattern_t pattern, uint32_t ms)
{
    switch (pattern) {
    case LED_RECORDING:
        return true;
    case LED_UPLOADING:
        return ms % 1000 < 500;
    case LED_WAITING:
        return ms % 1500 < 100 || (ms % 1500 >= 250 && ms % 1500 < 350);
    case LED_ERROR:
        return ms % 200 < 100;
    default:
        return false;
    }
}
