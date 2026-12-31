#pragma once

#include <stdbool.h>

#define SD_MOUNT "/sdcard"

bool sdcard_mount(void);
void sdcard_unmount(void);
