#pragma once

#include <stdbool.h>

#include "card.h"
#include "config.h"

typedef enum {
    UPLOADER_DONE,
    UPLOADER_RETRY, /* no Wi-Fi, or a temporary failure */
    UPLOADER_BAD_KEY,
    UPLOADER_ABORTED,
} uploader_result_t;

/* Uploads in a low priority task. card and config must stay valid while it runs. */
void uploader_start(const card_t *card, const recorder_config_t *config);

/* Asks it to stop. Returns at once: recording must not wait for the network. */
void uploader_abort(void);

bool uploader_running(void);

/* The outcome of the last run and how many recordings it delivered. */
uploader_result_t uploader_result(int *stored);
