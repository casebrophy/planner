#pragma once

#include <stdbool.h>
#include <stddef.h>

#include "card.h"

typedef enum {
    UPLOAD_STORED,   /* the server has it */
    UPLOAD_REJECTED, /* this file will never be accepted */
    UPLOAD_BAD_KEY,
    UPLOAD_LATER,    /* anything else */
} upload_verdict_t;

typedef struct {
    int status;     /* HTTP status; 0 if the server was not reached, -1 for a
                     * failure that concerns only this file */
    bool confirmed; /* the response body names the recording's id */
} upload_response_t;

upload_verdict_t upload_classify(upload_response_t response);

/* Builds <base>/api/v1/recordings?id=...[&recorded_at=...] for a file name. */
bool upload_url(char *out, size_t out_len, const char *base_url, const char *name);

typedef enum {
    BATCH_DONE,    /* nothing left to try */
    BATCH_RETRY,   /* something is waiting for a later attempt */
    BATCH_BAD_KEY, /* stopped: the key is wrong */
    BATCH_ABORTED,
} batch_result_t;

typedef struct {
    upload_response_t (*post)(void *ctx, const char *url, const char *path);
    bool (*abort_requested)(void *ctx);
    void *ctx;
} upload_transport_t;

/* Uploads waiting recordings, oldest first. stored counts successes. */
batch_result_t upload_batch(const card_t *card, const char *base_url,
                            const upload_transport_t *transport, int *stored);

/* True when a response body is the server's record of this id. */
bool upload_body_confirms(const char *body, const char *url);

/* Seconds to wait after this many failed attempts: 60, 120, 240 ... up to max. */
unsigned backoff_seconds(unsigned failures, unsigned max_seconds);
