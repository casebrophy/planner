#include "board.h"

#include "driver/gpio.h"
#include "esp_timer.h"
#include "freertos/FreeRTOS.h"
#include "freertos/semphr.h"
#include "freertos/task.h"
#include "sdkconfig.h"

#define BUTTON ((gpio_num_t)CONFIG_RECORDER_BUTTON_GPIO)
#define LED CONFIG_RECORDER_LED_GPIO
#ifdef CONFIG_RECORDER_LED_ACTIVE_LOW
#define LED_ON_LEVEL 0
#else
#define LED_ON_LEVEL 1
#endif

static SemaphoreHandle_t s_presses;
static volatile led_pattern_t s_pattern = LED_OFF;
static button_t s_button;

bool board_button_down(void)
{
    return gpio_get_level(BUTTON) == 0;
}

static void ui_task(void *arg)
{
    (void)arg;
    for (;;) {
        uint32_t now = (uint32_t)(esp_timer_get_time() / 1000);
        if (button_update(&s_button, board_button_down(), now)) {
            xSemaphoreGive(s_presses);
        }
        if (LED >= 0) {
            gpio_set_level((gpio_num_t)LED,
                           led_is_on(s_pattern, now) ? LED_ON_LEVEL : !LED_ON_LEVEL);
        }
        vTaskDelay(pdMS_TO_TICKS(10));
    }
}

void board_init(void)
{
    gpio_config_t button = {
        .pin_bit_mask = 1ULL << BUTTON,
        .mode = GPIO_MODE_INPUT,
        .pull_up_en = GPIO_PULLUP_ENABLE,
    };
    ESP_ERROR_CHECK(gpio_config(&button));
    if (LED >= 0) {
        gpio_reset_pin((gpio_num_t)LED);
        gpio_set_level((gpio_num_t)LED, !LED_ON_LEVEL);
        gpio_set_direction((gpio_num_t)LED, GPIO_MODE_OUTPUT);
    }

    s_presses = xSemaphoreCreateCounting(4, 0);
    configASSERT(s_presses);
    button_init(&s_button, board_button_down());
    BaseType_t ok = xTaskCreate(ui_task, "ui", 2560, NULL, 8, NULL);
    configASSERT(ok == pdPASS);
}

void board_led(led_pattern_t pattern)
{
    s_pattern = pattern;
}

bool board_wait_press(uint32_t timeout_ms)
{
    return xSemaphoreTake(s_presses, pdMS_TO_TICKS(timeout_ms)) == pdTRUE;
}

bool board_press_pending(void)
{
    return uxSemaphoreGetCount(s_presses) > 0;
}
