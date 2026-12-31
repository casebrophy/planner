#include "wifi.h"

#include <string.h>

#include "esp_event.h"
#include "esp_log.h"
#include "esp_netif.h"
#include "esp_netif_sntp.h"
#include "esp_wifi.h"
#include "freertos/FreeRTOS.h"
#include "freertos/event_groups.h"

#define GOT_IP BIT0
#define DISCONNECTED BIT1
#define SCAN_MAX 24

static const char *TAG = "wifi";

static EventGroupHandle_t s_events;
static bool s_initialised;
static bool s_started;
static bool s_clock_synced;

static void on_event(void *arg, esp_event_base_t base, int32_t id, void *data)
{
    (void)arg;
    (void)data;
    if (base == IP_EVENT && id == IP_EVENT_STA_GOT_IP) {
        xEventGroupSetBits(s_events, GOT_IP);
    } else if (base == WIFI_EVENT && id == WIFI_EVENT_STA_DISCONNECTED) {
        xEventGroupClearBits(s_events, GOT_IP);
        xEventGroupSetBits(s_events, DISCONNECTED);
    }
}

static esp_err_t init_once(void)
{
    if (s_initialised) {
        return ESP_OK;
    }
    s_events = xEventGroupCreate();
    if (!s_events) {
        return ESP_ERR_NO_MEM;
    }
    ESP_ERROR_CHECK(esp_netif_init());
    ESP_ERROR_CHECK(esp_event_loop_create_default());
    esp_netif_create_default_wifi_sta();

    wifi_init_config_t init = WIFI_INIT_CONFIG_DEFAULT();
    esp_err_t err = esp_wifi_init(&init);
    if (err != ESP_OK) {
        return err;
    }
    ESP_ERROR_CHECK(esp_event_handler_register(WIFI_EVENT, ESP_EVENT_ANY_ID, on_event, NULL));
    ESP_ERROR_CHECK(esp_event_handler_register(IP_EVENT, IP_EVENT_STA_GOT_IP, on_event, NULL));
    /* Passwords stay on the card, not in flash. */
    ESP_ERROR_CHECK(esp_wifi_set_storage(WIFI_STORAGE_RAM));
    ESP_ERROR_CHECK(esp_wifi_set_mode(WIFI_MODE_STA));
    s_initialised = true;
    return ESP_OK;
}

static bool join(const wifi_network_t *network, bool (*abort)(void))
{
    wifi_config_t config = {0};
    memcpy(config.sta.ssid, network->ssid, strnlen(network->ssid, sizeof config.sta.ssid));
    memcpy(config.sta.password, network->password,
           strnlen(network->password, sizeof config.sta.password));
    /* With a password, never fall for an open network of the same name. */
    config.sta.threshold.authmode = network->password[0] ? WIFI_AUTH_WPA_PSK : WIFI_AUTH_OPEN;

    esp_wifi_disconnect();
    vTaskDelay(pdMS_TO_TICKS(100));
    xEventGroupClearBits(s_events, GOT_IP | DISCONNECTED);
    if (esp_wifi_set_config(WIFI_IF_STA, &config) != ESP_OK || esp_wifi_connect() != ESP_OK) {
        return false;
    }
    for (int waited = 0; waited < 15000 && !abort(); waited += 100) {
        EventBits_t bits = xEventGroupWaitBits(s_events, GOT_IP | DISCONNECTED, pdFALSE, pdFALSE,
                                               pdMS_TO_TICKS(100));
        if (bits & GOT_IP) {
            return true;
        }
        if (bits & DISCONNECTED) {
            break;
        }
    }
    esp_wifi_disconnect();
    return false;
}

static void sync_clock(bool (*abort)(void))
{
    if (s_clock_synced) {
        return;
    }
    static bool running;
    if (!running) {
        esp_sntp_config_t sntp = ESP_NETIF_SNTP_DEFAULT_CONFIG("pool.ntp.org");
        running = esp_netif_sntp_init(&sntp) == ESP_OK;
    }
    for (int i = 0; running && i < 50 && !abort() && !s_clock_synced; i++) {
        s_clock_synced = esp_netif_sntp_sync_wait(pdMS_TO_TICKS(100)) == ESP_OK;
    }
}

static bool connect_any(const recorder_config_t *config, bool (*abort)(void))
{
    if (esp_wifi_scan_start(NULL, true) != ESP_OK) {
        return false;
    }
    static wifi_ap_record_t found[SCAN_MAX];
    uint16_t count = SCAN_MAX;
    if (esp_wifi_scan_get_ap_records(&count, found) != ESP_OK) {
        return false;
    }
    for (int i = 0; i < CONFIG_MAX_NETWORKS && !abort(); i++) {
        const wifi_network_t *network = &config->networks[i];
        for (int a = 0; network->ssid[0] && a < count; a++) {
            if (strcmp(network->ssid, (const char *)found[a].ssid) == 0) {
                if (join(network, abort)) {
                    ESP_LOGI(TAG, "joined network %d", i + 1);
                    return true;
                }
                break;
            }
        }
    }
    return false;
}

bool wifi_connect(const recorder_config_t *config, bool (*abort)(void))
{
    esp_err_t err = init_once();
    if (err == ESP_OK && !s_started) {
        err = esp_wifi_start();
        s_started = err == ESP_OK;
    }
    if (err != ESP_OK) {
        ESP_LOGE(TAG, "start: %s", esp_err_to_name(err));
        return false;
    }
    if (!(xEventGroupGetBits(s_events) & GOT_IP) && (abort() || !connect_any(config, abort))) {
        return false;
    }
    sync_clock(abort);
    return !abort();
}

void wifi_stop(void)
{
    if (s_started) {
        esp_wifi_stop();
        xEventGroupClearBits(s_events, GOT_IP);
        s_started = false;
    }
}
