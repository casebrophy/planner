#include "uploader.h"

#include <fcntl.h>
#include <stdatomic.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>

#include "esp_crt_bundle.h"
#include "esp_http_client.h"
#include "esp_log.h"
#include "freertos/FreeRTOS.h"
#include "freertos/task.h"
#include "upload.h"
#include "wifi.h"

static const char *TAG = "uploader";

static atomic_bool s_running;
static atomic_bool s_abort;
static uploader_result_t s_result;
static int s_stored;

typedef struct {
    const card_t *card;
    const recorder_config_t *config;
} job_t;

static job_t s_job;

static bool abort_requested(void)
{
    return atomic_load(&s_abort);
}

static bool abort_callback(void *ctx)
{
    (void)ctx;
    return abort_requested();
}

/* False only if the card could not be read. A send that fails still leaves
 * something to learn from the server. */
static bool send_file(esp_http_client_handle_t client, int fd)
{
    static char block[4096];
    ssize_t n;
    while ((n = read(fd, block, sizeof block)) > 0) {
        for (ssize_t sent = 0; sent < n;) {
            if (abort_requested()) {
                return true;
            }
            int w = esp_http_client_write(client, block + sent, (int)(n - sent));
            if (w <= 0) {
                return true;
            }
            sent += w;
        }
    }
    return n == 0;
}

static upload_response_t post(void *ctx, const char *url, const char *path)
{
    const recorder_config_t *config = ctx;
    upload_response_t response = {0};

    struct stat st;
    int fd = open(path, O_RDONLY);
    if (fd < 0 || fstat(fd, &st) != 0) {
        if (fd >= 0) {
            close(fd);
        }
        response.status = -1; /* trouble with this file only */
        return response;
    }

    esp_http_client_config_t http = {
        .url = url,
        .method = HTTP_METHOD_POST,
        .timeout_ms = 20000,
        .buffer_size_tx = 1024,
        .crt_bundle_attach = esp_crt_bundle_attach,
    };
    esp_http_client_handle_t client = esp_http_client_init(&http);
    if (client) {
        esp_http_client_set_header(client, "Content-Type", "audio/wav");
        esp_http_client_set_header(client, "X-API-Key", config->upload_key);

        if (esp_http_client_open(client, (int)st.st_size) == ESP_OK) {
            /* The server was reached, so a failure from here on is held
             * against this file alone and does not stop the others. */
            response.status = -1;
            /* A server may answer before reading everything, for a wrong key
             * or an id it already has, so look for an answer even if sending
             * failed. */
            if (send_file(client, fd) && !abort_requested() &&
                esp_http_client_fetch_headers(client) >= 0) {
                response.status = esp_http_client_get_status_code(client);
                static char body[512];
                int n = esp_http_client_read_response(client, body, sizeof body - 1);
                body[n > 0 ? n : 0] = '\0';
                response.confirmed = upload_body_confirms(body, url);
            }
        }
        esp_http_client_cleanup(client);
    }
    close(fd);
    ESP_LOGI(TAG, "%s: status %d", path, response.status);
    return response;
}

static uploader_result_t run(void)
{
    if (!wifi_connect(s_job.config, abort_requested)) {
        return abort_requested() ? UPLOADER_ABORTED : UPLOADER_RETRY;
    }
    upload_transport_t transport = {
        .post = post,
        .abort_requested = abort_callback,
        .ctx = (void *)s_job.config,
    };
    switch (upload_batch(s_job.card, s_job.config->base_url, &transport, &s_stored)) {
    case BATCH_DONE:
        return UPLOADER_DONE;
    case BATCH_BAD_KEY:
        ESP_LOGE(TAG, "the server refused upload_key");
        return UPLOADER_BAD_KEY;
    case BATCH_ABORTED:
        return UPLOADER_ABORTED;
    default:
        return UPLOADER_RETRY;
    }
}

static void upload_task(void *arg)
{
    (void)arg;
    s_result = run();
    atomic_store(&s_running, false);
    vTaskDelete(NULL);
}

void uploader_start(const card_t *card, const recorder_config_t *config)
{
    s_job = (job_t){card, config};
    s_stored = 0;
    atomic_store(&s_abort, false);
    atomic_store(&s_running, true);
    if (xTaskCreate(upload_task, "upload", 10240, NULL, 3, NULL) != pdPASS) {
        s_result = UPLOADER_RETRY;
        atomic_store(&s_running, false);
    }
}

void uploader_abort(void)
{
    atomic_store(&s_abort, true);
}

bool uploader_running(void)
{
    return atomic_load(&s_running);
}

uploader_result_t uploader_result(int *stored)
{
    *stored = s_stored;
    return s_result;
}
