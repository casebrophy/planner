#pragma once

#include <stdbool.h>
#include <stdint.h>

#define BUTTON_DEBOUNCE_MS 30

typedef struct {
    bool stable;    /* debounced: true while pressed */
    bool candidate; /* last raw reading */
    uint32_t since; /* when the raw reading last changed */
} button_t;

/* A button already held at start must be released before it counts again. */
void button_init(button_t *b, bool pressed_now);

/* Feed raw readings. Returns true once for each new press. */
bool button_update(button_t *b, bool pressed, uint32_t now_ms);

typedef enum {
    LED_OFF,
    LED_RECORDING, /* steady */
    LED_UPLOADING, /* slow blink */
    LED_WAITING,   /* two short flashes, then a pause */
    LED_ERROR,     /* fast blink */
} led_pattern_t;

bool led_is_on(led_pattern_t pattern, uint32_t ms);
