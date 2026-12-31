#include "upload.h"

#include <stdio.h>
#include <string.h>

upload_verdict_t upload_classify(upload_response_t response)
{
    switch (response.status) {
    case 200:
        /* A 200 from something in the way, such as a sign-in page, must not
         * cost a recording, so the answer also has to name it. */
        return response.confirmed ? UPLOAD_STORED : UPLOAD_LATER;
    case 400:
    case 413:
        return UPLOAD_REJECTED;
    case 401:
        return UPLOAD_BAD_KEY;
    default:
        return UPLOAD_LATER;
    }
}

bool upload_body_confirms(const char *body, const char *url)
{
    const char *id = strstr(url, "?id=");
    if (!id || strlen(id + 4) < UUID_CHARS) {
        return false;
    }
    char expected[UUID_CHARS + 10];
    snprintf(expected, sizeof expected, "\"id\":\"%.*s\"", UUID_CHARS, id + 4);
    return strstr(body, expected) != NULL;
}

bool upload_url(char *out, size_t out_len, const char *base_url, const char *name)
{
    char uuid[UUID_CHARS + 1], at[21];
    name_uuid(name, uuid);
    bool timed = name_recorded_at(name, at);
    int n = snprintf(out, out_len, "%s/api/v1/recordings?id=%s%s%s", base_url, uuid,
                     timed ? "&recorded_at=" : "", timed ? at : "");
    return n > 0 && (size_t)n < out_len;
}

batch_result_t upload_batch(const card_t *card, const char *base_url,
                            const upload_transport_t *transport, int *stored)
{
    char name[NAME_MAX_BYTES], after[NAME_MAX_BYTES] = "";
    batch_result_t result = BATCH_DONE;
    *stored = 0;

    while (card_next(card, after, name)) {
        if (transport->abort_requested(transport->ctx)) {
            return BATCH_ABORTED;
        }
        strcpy(after, name);

        char url[320], path[CARD_PATH_MAX];
        card_path(card, name, path);
        if (!upload_url(url, sizeof url, base_url, name)) {
            return BATCH_RETRY;
        }

        upload_response_t response = transport->post(transport->ctx, url, path);
        switch (upload_classify(response)) {
        case UPLOAD_STORED:
            /* A failed delete only means a harmless repeat of the upload. */
            if (card_delete(card, name)) {
                (*stored)++;
            } else {
                result = BATCH_RETRY;
            }
            break;
        case UPLOAD_REJECTED:
            if (!card_reject(card, name)) {
                result = BATCH_RETRY;
            }
            break;
        case UPLOAD_BAD_KEY:
            return BATCH_BAD_KEY;
        case UPLOAD_LATER:
            if (transport->abort_requested(transport->ctx)) {
                return BATCH_ABORTED;
            }
            /* With no answer at all, the next file would fare no better. */
            if (response.status == 0) {
                return BATCH_RETRY;
            }
            result = BATCH_RETRY;
            break;
        }
    }
    return result;
}

unsigned backoff_seconds(unsigned failures, unsigned max_seconds)
{
    unsigned seconds = 60;
    for (unsigned i = 1; i < failures && seconds < max_seconds; i++) {
        seconds *= 2;
    }
    return seconds < max_seconds ? seconds : max_seconds;
}
