#!/bin/sh
# Builds the tests for the ESP32-S3 and runs them in QEMU. Run inside the IDF image:
#   docker run --rm -v "$PWD":/project -w /project espressif/idf:v5.4.1 test/qemu.sh
set -eu
. "$IDF_PATH/export.sh" >/dev/null 2>&1
build=${BUILD_DIR:-/tmp/qemu-tests}
cd "$(dirname "$0")/qemu_app"
idf.py -B "$build" -D SDKCONFIG="$build/sdkconfig" build >"$build.log" 2>&1 ||
    { tail -40 "$build.log"; exit 1; }
(cd "$build" && esptool.py --chip esp32s3 merge_bin --fill-flash-size 8MB -o flash.bin @flash_args >/dev/null)
timeout 60 qemu-system-xtensa -nographic -machine esp32s3 \
    -drive file="$build/flash.bin",if=mtd,format=raw >"$build/qemu.log" 2>&1 &
pid=$!
while kill -0 $pid 2>/dev/null; do
    grep -q 'QEMU TESTS:' "$build/qemu.log" && break
    sleep 1
done
kill $pid 2>/dev/null || true
grep -E 'FAIL|checks|QEMU TESTS|abort|Guru' "$build/qemu.log" || { tail -30 "$build/qemu.log"; exit 1; }
grep -q 'QEMU TESTS: PASSED' "$build/qemu.log"
