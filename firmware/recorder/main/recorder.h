#pragma once

#include <stdbool.h>

#include "card.h"

/* Call once at boot, before Wi-Fi or the microphone start: it reserves the
 * audio buffer while memory is unfragmented and seeds the recording ids. */
void recorder_init(void);

/* Starts buffering audio. Call as early as possible: the card can be mounted
 * while the first words are already being kept. */
bool recorder_capture_start(void);

/* Stops the microphone and drops whatever was not written. */
void recorder_capture_stop(void);

/* Writes the captured audio to the card until the button is pressed or the
 * length limit is reached. Starts capture if needed and stops it before returning.
 * False if the card failed; what reached the card is kept. */
bool recorder_record(const card_t *card, int max_minutes);
