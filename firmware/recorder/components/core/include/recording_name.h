#pragma once

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <time.h>

/* A file name is "<recorded_at>_<uuid><extension>", for example
 * 20261231T235959Z_0f8fad5b-d9cb-469f-a165-70867728950e.wav
 * Everything an upload needs is in the name, so it survives a reset and can never
 * get separated from the audio. An unset clock gives 00000000T000000Z. */

#define UUID_CHARS 36
#define NAME_STAMP_CHARS 16
#define NAME_STEM_CHARS (NAME_STAMP_CHARS + 1 + UUID_CHARS)
#define NAME_MAX_BYTES (NAME_STEM_CHARS + 6)

#define NAME_PART_EXT ".part" /* being recorded, or interrupted */
#define NAME_DONE_EXT ".wav"  /* complete and waiting for upload */

/* Times before this mean the clock was never set. */
#define CLOCK_SET_AFTER ((time_t)1735689600) /* 2025-01-01 */

/* Formats 16 random bytes as a version 4 UUID. */
void uuid_format(const uint8_t random[16], char out[UUID_CHARS + 1]);

void name_make(char out[NAME_MAX_BYTES], time_t now, const char *uuid, const char *ext);

/* True when name is one of ours with this extension. */
bool name_matches(const char *name, const char *ext);

void name_uuid(const char *name, char out[UUID_CHARS + 1]);

/* Writes the RFC 3339 time, or returns false when the clock was not set. */
bool name_recorded_at(const char *name, char out[21]);
