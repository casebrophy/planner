#pragma once

#include <stdbool.h>
#include <stddef.h>

#include "recording_name.h"

/* The recordings on the card. A file moves from <rec>/x.part to <rec>/x.wav and
 * from there is either deleted after the server has it, or moved to <rejected>.
 * Nothing else removes a file that holds audio. */

#define CARD_PATH_MAX 160

typedef struct {
    char rec_dir[48];
    char rejected_dir[48];
} card_t;

/* Creates the two directories under root. */
bool card_init(card_t *card, const char *root);

void card_path(const card_t *card, const char *name, char out[CARD_PATH_MAX]);

/* Gives a .part file a correct header and its final name. A file with no audio
 * is removed. Returns false if the file had to be left as it was. */
bool card_finalize(const card_t *card, const char *part_name);

/* Finalizes every interrupted recording. Only call while nothing is recording.
 * Returns how many could not be finalized. */
int card_recover(const card_t *card);

/* The first finished recording that sorts after `after` ("" for the oldest). */
bool card_next(const card_t *card, const char *after, char out[NAME_MAX_BYTES]);

int card_waiting_count(const card_t *card);
int card_rejected_count(const card_t *card);

bool card_delete(const card_t *card, const char *name);
bool card_reject(const card_t *card, const char *name);
