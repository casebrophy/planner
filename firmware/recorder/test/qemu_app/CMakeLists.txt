# The host tests again, on the ESP32-S3 in QEMU with a FAT partition in flash.
cmake_minimum_required(VERSION 3.16)

include($ENV{IDF_PATH}/tools/cmake/project.cmake)
set(EXTRA_COMPONENT_DIRS ../../components)
set(COMPONENTS main)
project(recorder_tests)
