#include "config.h"

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static bool is_space(char c)
{
    return c == ' ' || c == '\t' || c == '\r';
}

/* Narrows [*start, *end) to exclude surrounding blanks. */
static void trim(const char **start, const char **end)
{
    while (*start < *end && is_space(**start)) {
        (*start)++;
    }
    while (*end > *start && is_space((*end)[-1])) {
        (*end)--;
    }
}

static bool copy_value(char *dst, size_t dst_len, const char *value)
{
    if (strlen(value) >= dst_len) {
        return false;
    }
    strcpy(dst, value);
    return true;
}

static const char *apply(recorder_config_t *c, const char *key, const char *value)
{
    static const char too_long[] = "value is too long";

    if (strncmp(key, "wifi", 4) == 0 && key[4] >= '1' && key[4] < '1' + CONFIG_MAX_NETWORKS) {
        wifi_network_t *net = &c->networks[key[4] - '1'];
        if (strcmp(key + 5, "_ssid") == 0) {
            return copy_value(net->ssid, sizeof net->ssid, value) ? NULL : too_long;
        }
        if (strcmp(key + 5, "_password") == 0) {
            return copy_value(net->password, sizeof net->password, value) ? NULL : too_long;
        }
    } else if (strcmp(key, "base_url") == 0) {
        if (!copy_value(c->base_url, sizeof c->base_url, value)) {
            return too_long;
        }
        size_t n = strlen(c->base_url);
        while (n > 0 && c->base_url[n - 1] == '/') {
            c->base_url[--n] = '\0';
        }
        return NULL;
    } else if (strcmp(key, "upload_key") == 0) {
        return copy_value(c->upload_key, sizeof c->upload_key, value) ? NULL : too_long;
    } else if (strcmp(key, "allow_http") == 0) {
        if (strcmp(value, "true") == 0 || strcmp(value, "false") == 0) {
            c->allow_http = value[0] == 't';
            return NULL;
        }
        return "allow_http must be true or false";
    } else if (strcmp(key, "max_minutes") == 0) {
        char *end;
        long minutes = strtol(value, &end, 10);
        if (*value == '\0' || *end != '\0' || minutes < 1 || minutes > CONFIG_MAX_MINUTES) {
            return "max_minutes is out of range";
        }
        c->max_minutes = (int)minutes;
        return NULL;
    }
    return "unknown setting";
}

void config_parse(const char *text, int default_max_minutes, recorder_config_t *out,
                  char *error, size_t error_len)
{
    memset(out, 0, sizeof *out);
    out->max_minutes = default_max_minutes;
    if (error_len) {
        error[0] = '\0';
    }

    if (strncmp(text, "\xef\xbb\xbf", 3) == 0) {
        text += 3; /* Windows editors add a byte order mark */
    }

    for (int line = 1; *text != '\0'; line++) {
        const char *start = text;
        const char *end = strchr(text, '\n');
        if (!end) {
            end = text + strlen(text);
        }
        text = *end ? end + 1 : end;

        trim(&start, &end);
        /* Comments only at the start of a line: passwords may contain '#'. */
        if (start == end || *start == '#') {
            continue;
        }

        const char *problem = "expected key=value";
        const char *eq = memchr(start, '=', (size_t)(end - start));
        if (eq) {
            const char *key_start = start, *key_end = eq, *value_start = eq + 1, *value_end = end;
            trim(&key_start, &key_end);
            trim(&value_start, &value_end);

            char key[24], value[200];
            size_t key_len = (size_t)(key_end - key_start);
            size_t value_len = (size_t)(value_end - value_start);
            if (key_len >= sizeof key) {
                problem = "unknown setting";
            } else if (value_len >= sizeof value) {
                problem = "value is too long";
            } else {
                memcpy(key, key_start, key_len);
                key[key_len] = '\0';
                memcpy(value, value_start, value_len);
                value[value_len] = '\0';
                problem = apply(out, key, value);
            }
        }
        /* The line's text is left out: it may hold a password. */
        if (problem && error_len && error[0] == '\0') {
            snprintf(error, error_len, "line %d: %s", line, problem);
        }
    }
}

bool config_can_upload(const recorder_config_t *c, char *error, size_t error_len)
{
    const char *problem = NULL;
    bool has_network = false;
    for (int i = 0; i < CONFIG_MAX_NETWORKS; i++) {
        has_network |= c->networks[i].ssid[0] != '\0';
    }

    if (!has_network) {
        problem = "no wifi network";
    } else if (c->upload_key[0] == '\0') {
        problem = "no upload_key";
    } else if (strncmp(c->base_url, "http://", 7) == 0 && c->base_url[7]) {
        problem = c->allow_http ? NULL : "base_url is http:// but allow_http is not true";
    } else if (strncmp(c->base_url, "https://", 8) != 0 || !c->base_url[8]) {
        problem = "base_url must start with https://";
    }

    if (error_len) {
        snprintf(error, error_len, "%s", problem ? problem : "");
    }
    return problem == NULL;
}
