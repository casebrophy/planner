#pragma once

#include <stdbool.h>

#include "config.h"

/* Joins the first configured network that is in range, and sets the clock.
 * Returns early with false once abort() is true. */
bool wifi_connect(const recorder_config_t *config, bool (*abort)(void));

void wifi_stop(void);
