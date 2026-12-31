/* Wake, record when asked, upload what is waiting, sleep. */
#include <stdio.h>
#include <time.h>

#include "board.h"
#include "card.h"
#include "config.h"
#include "driver/rtc_io.h"
#include "esp_attr.h"
#include "esp_log.h"
#include "esp_sleep.h"
#include "esp_system.h"
#include "freertos/FreeRTOS.h"
#include "freertos/task.h"
#include "nvs_flash.h"
#include "recorder.h"
#include "sdcard.h"
#include "sdkconfig.h"
#include "upload.h"
#include "uploader.h"
#include "wifi.h"

#define BUTTON ((gpio_num_t)CONFIG_RECORDER_BUTTON_GPIO)
#define RETRY_MAX_SECONDS (CONFIG_RECORDER_RETRY_MAX_MINUTES * 60)
#define ERROR_SHOWN_MS 5000
#define WAITING_SHOWN_MS 3000
#define STUCK_BUTTON_MS 10000

static const char *TAG = "main";

/* Kept through deep sleep, so the backoff keeps growing. */
static RTC_DATA_ATTR unsigned s_failures;

static card_t s_card;
static recorder_config_t s_config;
static bool s_card_ready;
static bool s_can_upload;
static bool s_bad_key;
static bool s_recording_failed;

static bool mount_card(void)
{
    if (s_card_ready) {
        return true;
    }
    s_card_ready = sdcard_mount() && card_init(&s_card, SD_MOUNT);
    if (!s_card_ready) {
        return false;
    }
    int stuck = card_recover(&s_card);
    if (stuck) {
        ESP_LOGE(TAG, "%d interrupted recordings could not be repaired", stuck);
    }
    return true;
}

static void load_config(void)
{
    static char text[2048];
    size_t len = 0;
    FILE *f = fopen(SD_MOUNT "/config.txt", "r");
    if (f) {
        len = fread(text, 1, sizeof text - 1, f);
        fclose(f);
    }
    text[len] = '\0';

    char error[96];
    config_parse(text, CONFIG_RECORDER_MAX_MINUTES, &s_config, error, sizeof error);
    if (error[0]) {
        ESP_LOGW(TAG, "config.txt %s", error);
    }
    s_can_upload = config_can_upload(&s_config, error, sizeof error);
    if (!s_can_upload) {
        ESP_LOGE(TAG, "uploads off: %s", f ? error : "no config.txt on the card");
    }
}

static void record(void)
{
    recorder_capture_start(); /* before anything slow */
    if (!s_card_ready && mount_card()) {
        load_config();
    }
    if (!s_card_ready) {
        recorder_capture_stop();
        s_recording_failed = true;
        return;
    }
    s_recording_failed = !recorder_record(&s_card, s_config.max_minutes);
}

static int waiting(void)
{
    return s_card_ready ? card_waiting_count(&s_card) : 0;
}

static bool has_error(void)
{
    return !s_card_ready || !s_can_upload || s_bad_key || s_recording_failed ||
           card_rejected_count(&s_card) > 0;
}

/* Only returns if the button was pressed while getting ready. */
static void try_sleep(void)
{
    wifi_stop();

    /* Sleeping with the button down would wake at once and record. */
    int held_ms = 0;
    while (board_button_down() && held_ms < STUCK_BUTTON_MS) {
        vTaskDelay(pdMS_TO_TICKS(50));
        held_ms += 50;
    }
    bool stuck = held_ms >= STUCK_BUTTON_MS;
    vTaskDelay(pdMS_TO_TICKS(50));
    if (board_press_pending()) {
        return;
    }

    unsigned seconds = 0;
    if (!s_card_ready) {
        seconds = RETRY_MAX_SECONDS; /* the card may hold recordings */
    } else if (waiting() > 0 && s_can_upload && !s_bad_key) {
        seconds = backoff_seconds(s_failures, RETRY_MAX_SECONDS);
    }
    sdcard_unmount();
    s_card_ready = false;
    board_led(LED_OFF);
    vTaskDelay(pdMS_TO_TICKS(30));

    if (stuck) {
        /* Squashed or broken: look again later instead of waking on it. A press
         * arriving just now still wakes the chip at once. */
        seconds = 60;
    } else {
        ESP_ERROR_CHECK(rtc_gpio_pullup_en(BUTTON));
        ESP_ERROR_CHECK(rtc_gpio_pulldown_dis(BUTTON));
        ESP_ERROR_CHECK(esp_sleep_enable_ext0_wakeup(BUTTON, 0));
    }
    if (seconds) {
        ESP_ERROR_CHECK(esp_sleep_enable_timer_wakeup((uint64_t)seconds * 1000000));
    }
    ESP_LOGI(TAG, "sleeping, retry in %u s", seconds);
    esp_deep_sleep_start();
}

static void handle_upload_result(void)
{
    int stored;
    uploader_result_t result = uploader_result(&stored);
    if (stored > 0 || result == UPLOADER_DONE) {
        s_failures = 0;
    }
    if (result == UPLOADER_RETRY) {
        s_failures++;
    }
    s_bad_key = result == UPLOADER_BAD_KEY;
}

void app_main(void)
{
    bool record_now = esp_sleep_get_wakeup_cause() == ESP_SLEEP_WAKEUP_EXT0;
    rtc_gpio_deinit(BUTTON);
    /* Writing to the card must not wait behind the uploader. */
    vTaskPrioritySet(NULL, 6);

    board_init();
    recorder_init();
    if (record_now) {
        recorder_capture_start();
    }

    esp_err_t err = nvs_flash_init(); /* the Wi-Fi driver needs it */
    if (err == ESP_ERR_NVS_NO_FREE_PAGES || err == ESP_ERR_NVS_NEW_VERSION_FOUND) {
        ESP_ERROR_CHECK(nvs_flash_erase());
        err = nvs_flash_init();
    }
    ESP_ERROR_CHECK(err);

    if (mount_card()) {
        load_config();
    }
    if (record_now) {
        record();
    }

    /* A weak battery that browns out on Wi-Fi would otherwise loop. */
    bool want_upload = true;
    if (esp_reset_reason() == ESP_RST_BROWNOUT) {
        ESP_LOGW(TAG, "brownout: not uploading for now, charge the battery");
        s_failures = 100;
        want_upload = false;
    }

    bool uploading = false;
    int idle_ms = 0;
    for (;;) {
        if (board_wait_press(100)) {
            uploader_abort();
            record();
            want_upload = true;
            idle_ms = 0;
            continue;
        }
        if (uploader_running()) {
            board_led(LED_UPLOADING);
            continue;
        }
        if (uploading) {
            uploading = false;
            board_led(LED_OFF);
            handle_upload_result();
            idle_ms = 0;
        }
        if (want_upload) {
            want_upload = false;
            /* Also connect when the clock is unset, so that the next
             * recording knows when it was made. */
            if (s_can_upload && (waiting() > 0 || time(NULL) < CLOCK_SET_AFTER)) {
                uploader_start(&s_card, &s_config);
                uploading = true;
                continue;
            }
        }

        /* Nothing to do: stay up briefly, show the state, then sleep. */
        idle_ms += 100;
        int quiet_ms = CONFIG_RECORDER_IDLE_SECONDS * 1000;
        int shown_ms = 0;
        if (has_error()) {
            shown_ms = ERROR_SHOWN_MS;
            board_led(LED_ERROR);
        } else if (waiting() > 0) {
            shown_ms = WAITING_SHOWN_MS;
            board_led(LED_WAITING);
        }
        if (idle_ms >= (shown_ms > quiet_ms ? shown_ms : quiet_ms)) {
            try_sleep();
            idle_ms = 0;
        }
    }
}
