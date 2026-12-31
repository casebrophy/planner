cmake_minimum_required(VERSION 3.16)

include($ENV{IDF_PATH}/tools/cmake/project.cmake)
# Build only what main needs.
set(COMPONENTS main)
project(recorder)
