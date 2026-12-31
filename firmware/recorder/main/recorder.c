#include "recorder.h"

#include <errno.h>
#include <fcntl.h>
#include <stdint.h>
#include <string.h>
#include <time.h>
#include <unistd.h>

#include "audio_filter.h"
#include "board.h"
#include "bootloader_random.h"
#include "driver/i2s_pdm.h"
#include "esp_attr.h"
#include "esp_log.h"
#include "esp_random.h"
#include "esp_timer.h"
#include "freertos/FreeRTOS.h"
#include "freertos/semphr.h"
#include "freertos/stream_buffer.h"
#include "freertos/task.h"
#include "mbedtls/sha256.h"
#include "sdkconfig.h"
#include "wav.h"

#define CHUNK_BYTES 640 /* 20 ms */
#define WRITE_BYTES 4096
#define SYNC_EVERY_US 1000000 /* the most a power cut can lose, plus the buffer */

static const char *TAG = "recorder";

static uint8_t s_seed[32];
static i2s_chan_handle_t s_mic;
static StreamBufferHandle_t s_buffer;
static SemaphoreHandle_t s_capture_done;
static volatile bool s_capturing;
static volatile unsigned s_overruns;     /* chunks dropped: the card was too slow */
static volatile unsigned s_dma_overruns; /* the capture task itself was late */

void recorder_init(void)
{
    s_buffer = xStreamBufferCreate(CONFIG_RECORDER_BUFFER_KB * 1024, WRITE_BYTES);
    s_capture_done = xSemaphoreCreateBinary();
    configASSERT(s_buffer && s_capture_done);

    /* Without the radio the hardware generator needs this entropy source. */
    bootloader_random_enable();
    esp_fill_random(s_seed, sizeof s_seed);
    bootloader_random_disable();
}

/* A repeated id would make the server drop a new recording as already stored. */
static void new_uuid(char out[UUID_CHARS + 1])
{
    struct {
        uint8_t seed[32];
        uint32_t random;
        int64_t uptime_us;
    } input;
    memset(&input, 0, sizeof input);
    memcpy(input.seed, s_seed, sizeof s_seed);
    input.random = esp_random();
    input.uptime_us = esp_timer_get_time();

    uint8_t digest[32];
    mbedtls_sha256((const uint8_t *)&input, sizeof input, digest, 0);
    uuid_format(digest, out);
}

static IRAM_ATTR bool on_dma_overflow(i2s_chan_handle_t handle, i2s_event_data_t *event, void *ctx)
{
    (void)handle;
    (void)event;
    (void)ctx;
    s_dma_overruns++;
    return false;
}

static void capture_task(void *arg)
{
    (void)arg;
    static int16_t chunk[CHUNK_BYTES / 2];
    audio_filter_t filter = {0};
    while (s_capturing) {
        size_t got = 0;
        if (i2s_channel_read(s_mic, chunk, sizeof chunk, &got, 100) != ESP_OK || got == 0) {
            continue;
        }
        audio_filter(&filter, chunk, got / 2, CONFIG_RECORDER_MIC_GAIN);
        /* Whole chunks only, so samples never get split. */
        if (xStreamBufferSpacesAvailable(s_buffer) >= got) {
            xStreamBufferSend(s_buffer, chunk, got, 0);
        } else {
            s_overruns++;
        }
    }
    xSemaphoreGive(s_capture_done);
    vTaskDelete(NULL);
}

static esp_err_t mic_open(void)
{
    i2s_chan_config_t chan = I2S_CHANNEL_DEFAULT_CONFIG(I2S_NUM_0, I2S_ROLE_MASTER);
    chan.dma_desc_num = 8;
    chan.dma_frame_num = CHUNK_BYTES / 2;
    esp_err_t err = i2s_new_channel(&chan, NULL, &s_mic);
    if (err != ESP_OK) {
        return err;
    }

    i2s_pdm_rx_config_t pdm = {
        .clk_cfg = I2S_PDM_RX_CLK_DEFAULT_CONFIG(WAV_SAMPLE_RATE),
        .slot_cfg = I2S_PDM_RX_SLOT_DEFAULT_CONFIG(I2S_DATA_BIT_WIDTH_16BIT, I2S_SLOT_MODE_MONO),
        .gpio_cfg = {
            .clk = CONFIG_RECORDER_MIC_CLK_GPIO,
            .din = CONFIG_RECORDER_MIC_DATA_GPIO,
        },
    };
#ifdef CONFIG_RECORDER_MIC_RIGHT_SLOT
    pdm.slot_cfg.slot_mask = I2S_PDM_SLOT_RIGHT;
#endif
    i2s_event_callbacks_t callbacks = {.on_recv_q_ovf = on_dma_overflow};

    err = i2s_channel_init_pdm_rx_mode(s_mic, &pdm);
    if (err == ESP_OK) {
        err = i2s_channel_register_event_callback(s_mic, &callbacks, NULL);
    }
    if (err == ESP_OK) {
        err = i2s_channel_enable(s_mic);
    }
    if (err != ESP_OK) {
        i2s_del_channel(s_mic);
        s_mic = NULL;
    }
    return err;
}

bool recorder_capture_start(void)
{
    if (s_capturing) {
        return true;
    }
    xStreamBufferReset(s_buffer);
    s_overruns = 0;
    s_dma_overruns = 0;

    esp_err_t err = mic_open();
    if (err != ESP_OK) {
        ESP_LOGE(TAG, "microphone: %s", esp_err_to_name(err));
        return false;
    }
    s_capturing = true;
    if (xTaskCreatePinnedToCore(capture_task, "capture", 3072, NULL, 20, NULL, 1) != pdPASS) {
        s_capturing = false;
        i2s_channel_disable(s_mic);
        i2s_del_channel(s_mic);
        s_mic = NULL;
        return false;
    }
    return true;
}

void recorder_capture_stop(void)
{
    if (!s_capturing) {
        return;
    }
    s_capturing = false;
    xSemaphoreTake(s_capture_done, portMAX_DELAY);
    i2s_channel_disable(s_mic);
    i2s_del_channel(s_mic);
    s_mic = NULL;
}

static bool write_all(int fd, const uint8_t *data, size_t len)
{
    while (len > 0) {
        ssize_t n = write(fd, data, len);
        if (n <= 0) {
            return false;
        }
        data += n;
        len -= (size_t)n;
    }
    return true;
}

bool recorder_record(const card_t *card, int max_minutes)
{
    if (!recorder_capture_start()) {
        return false;
    }

    char uuid[UUID_CHARS + 1], name[NAME_MAX_BYTES], path[CARD_PATH_MAX];
    new_uuid(uuid);
    name_make(name, time(NULL), uuid, NAME_PART_EXT);
    card_path(card, name, path);

    int fd = open(path, O_WRONLY | O_CREAT | O_EXCL, 0664);
    if (fd < 0) {
        ESP_LOGE(TAG, "create %s: %s", name, strerror(errno));
        recorder_capture_stop();
        return false;
    }
    ESP_LOGI(TAG, "recording %s", name);
    board_led(LED_RECORDING);

    uint8_t header[WAV_HEADER_BYTES];
    wav_header(header, 0);
    bool ok = write_all(fd, header, sizeof header);

    static uint8_t block[WRITE_BYTES];
    uint32_t limit = (uint32_t)max_minutes * 60 * WAV_BYTES_PER_SECOND;
    uint32_t written = 0;
    int64_t synced_at = esp_timer_get_time();

    while (ok && written < limit) {
        /* A press while the last audio drains stays queued: it starts the next one. */
        if (s_capturing && board_wait_press(0)) {
            /* Stop listening, then save what is still buffered. */
            recorder_capture_stop();
        }
        size_t n = xStreamBufferReceive(s_buffer, block, sizeof block,
                                        s_capturing ? pdMS_TO_TICKS(200) : 0);
        if (n == 0 && !s_capturing) {
            break;
        }
        if (n > limit - written) {
            n = limit - written;
        }
        ok = write_all(fd, block, n);
        written += n;

        if (ok && esp_timer_get_time() - synced_at >= SYNC_EVERY_US) {
            ok = fsync(fd) == 0;
            synced_at = esp_timer_get_time();
        }
    }
    recorder_capture_stop();
    board_led(LED_OFF);

    if (!ok) {
        ESP_LOGE(TAG, "writing failed (card full?): %s", strerror(errno));
    }
    ok = close(fd) == 0 && ok;
    /* The same path as recovery after a power cut. If it fails, boot retries. */
    if (!card_finalize(card, name)) {
        ESP_LOGE(TAG, "could not finish %s, will retry at next start", name);
        ok = false;
    }
    ESP_LOGI(TAG, "saved %u s, dropped chunks %u, DMA overruns %u",
             (unsigned)(written / WAV_BYTES_PER_SECOND), s_overruns, s_dma_overruns);
    return ok;
}
