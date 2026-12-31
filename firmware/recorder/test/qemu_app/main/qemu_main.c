#include "esp_vfs_fat.h"
#include "test.h"

void app_main(void)
{
    esp_vfs_fat_mount_config_t mount = {.format_if_mount_failed = true, .max_files = 5};
    wl_handle_t wl;
    if (esp_vfs_fat_spiflash_mount_rw_wl("/flash", "storage", &mount, &wl) != ESP_OK) {
        printf("QEMU TESTS: could not mount\n");
        return;
    }
    printf("QEMU TESTS: %s\n", run_tests("/flash") == 0 ? "PASSED" : "FAILED");
}
