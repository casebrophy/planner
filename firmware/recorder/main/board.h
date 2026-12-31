#pragma once

#include <stdbool.h>
#include <stdint.h>

#include "ui.h"

/* Button and status LED, serviced by one small task. */
void board_init(void);

void board_led(led_pattern_t pattern);

/* Waits for a new button press and consumes it. */
bool board_wait_press(uint32_t timeout_ms);

bool board_press_pending(void);

/* The raw, current state of the pin. */
bool board_button_down(void);
