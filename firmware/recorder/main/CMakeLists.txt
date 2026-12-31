idf_component_register(
    SRCS "main.c" "board.c" "recorder.c" "sdcard.c" "wifi.c" "uploader.c"
    INCLUDE_DIRS "."
    PRIV_REQUIRES core fatfs sdmmc esp_driver_sdspi esp_driver_spi esp_driver_i2s
                  esp_driver_gpio esp_wifi esp_netif esp_event nvs_flash esp_http_client
                  esp-tls mbedtls esp_timer esp_hw_support bootloader_support)
