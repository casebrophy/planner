#include "sdcard.h"

#include "driver/sdspi_host.h"
#include "driver/spi_common.h"
#include "esp_log.h"
#include "esp_vfs_fat.h"
#include "sdkconfig.h"
#include "sdmmc_cmd.h"

static const char *TAG = "sdcard";
static sdmmc_card_t *s_card;

bool sdcard_mount(void)
{
    if (s_card) {
        return true;
    }
    sdmmc_host_t host = SDSPI_HOST_DEFAULT();
    spi_bus_config_t bus = {
        .mosi_io_num = CONFIG_RECORDER_SD_MOSI_GPIO,
        .miso_io_num = CONFIG_RECORDER_SD_MISO_GPIO,
        .sclk_io_num = CONFIG_RECORDER_SD_SCK_GPIO,
        .quadwp_io_num = -1,
        .quadhd_io_num = -1,
        .max_transfer_sz = 4096,
    };
    esp_err_t err = spi_bus_initialize(host.slot, &bus, SDSPI_DEFAULT_DMA);
    if (err != ESP_OK) {
        ESP_LOGE(TAG, "spi: %s", esp_err_to_name(err));
        return false;
    }

    sdspi_device_config_t slot = SDSPI_DEVICE_CONFIG_DEFAULT();
    slot.gpio_cs = CONFIG_RECORDER_SD_CS_GPIO;
    slot.host_id = host.slot;
    esp_vfs_fat_mount_config_t mount = {
        .format_if_mount_failed = false, /* never: the card may hold recordings */
        .max_files = 5,
        .allocation_unit_size = 16 * 1024,
    };
    err = esp_vfs_fat_sdspi_mount(SD_MOUNT, &host, &slot, &mount, &s_card);
    if (err != ESP_OK) {
        ESP_LOGE(TAG, "mount: %s", esp_err_to_name(err));
        spi_bus_free(host.slot);
        s_card = NULL;
        return false;
    }
    return true;
}

void sdcard_unmount(void)
{
    if (!s_card) {
        return;
    }
    sdmmc_host_t host = SDSPI_HOST_DEFAULT();
    esp_vfs_fat_sdcard_unmount(SD_MOUNT, s_card);
    spi_bus_free(host.slot);
    s_card = NULL;
}
