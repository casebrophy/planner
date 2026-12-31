#pragma once

#include <stdbool.h>
#include <stddef.h>

#define CONFIG_MAX_NETWORKS 3
/* The server takes 200 MB, which is about 109 minutes of audio. */
#define CONFIG_MAX_MINUTES 100

typedef struct {
    char ssid[33];
    char password[65];
} wifi_network_t;

typedef struct {
    wifi_network_t networks[CONFIG_MAX_NETWORKS]; /* unused slots have an empty ssid */
    char base_url[160];                           /* without a trailing slash */
    char upload_key[160];
    bool allow_http;
    int max_minutes;
} recorder_config_t;

/* Reads key=value text. Lines that fail are skipped and the first problem is
 * described in error. Settings that did parse are kept either way, so a typo
 * elsewhere does not lose max_minutes. */
void config_parse(const char *text, int default_max_minutes, recorder_config_t *out,
                  char *error, size_t error_len);

/* True when there is enough to upload: a network, a permitted URL and a key. */
bool config_can_upload(const recorder_config_t *config, char *error, size_t error_len);
