# Pocket voice recorder for the planner

Press the button, speak, press again. The recording is saved to the microSD card at once. When one of your Wi-Fi networks is in range it is uploaded to your planner, and it is removed from the card only after the planner confirms that it has it.

Nobody has run this on real hardware yet. Please read "What was tested" before you rely on it.

## Parts

- Seeed Studio XIAO ESP32S3 **Sense** (the version with the microphone and microSD expansion board).
- A microSD card of 32 GB or smaller, formatted as FAT32.
- A momentary push button (normally open).
- An LED and a resistor of about 330 to 1000 ohms. It is needed because the board's own user LED cannot be used.
- A single cell 3.7 V LiPo battery with a protection circuit, if you want it portable.

## Wiring

| What | XIAO pad | GPIO | Connect to |
|------|----------|------|------------|
| Button | D0 | 1 | The other leg of the button goes to GND. No resistor is needed. |
| LED | D1 | 2 | Resistor, then the LED's long leg. The short leg goes to GND. |
| Battery | BAT+ and BAT- | | On the back of the XIAO. Check the polarity twice. |

These are fixed by the board and need no wiring: microphone clock GPIO42 and data GPIO41, SD card CS GPIO21, SCK GPIO7, MISO GPIO8 and MOSI GPIO9. Pads D8, D9 and D10 are GPIO7 to 9, so do not use them for anything else.

GPIO21 is both the SD card's chip select and the board's orange user LED. That is why the status LED is separate. The orange LED will flicker when the card is being used.

Sources for the pins:

- <https://wiki.seeedstudio.com/xiao_esp32s3_pin_multiplexing/> (SD card, microphone, user LED, and the J3 jumper)
- <https://wiki.seeedstudio.com/xiao_esp32s3_sense_mic/> (microphone pins, card size and format)
- <https://wiki.seeedstudio.com/xiao_esp32s3_getting_started> (pin map, charging, sleep current)

The wiki says that the J3 pads on the expansion board must be connected for the SD card to work. If the card never mounts, check them.

To use a different ESP32-S3 board with a PDM microphone, change the pins with `idf.py menuconfig` under "Voice recorder". The button must be on GPIO 0 to 21, because only those can wake the chip from deep sleep.

## Build and flash

With Docker, from this folder:

```sh
docker run --rm -v "$PWD":/project -w /project espressif/idf:v5.4.1 idf.py build
```

Then flash from your computer with esptool (`pip install esptool`). Use your own port name, for example `/dev/ttyACM0` on Linux or `/dev/cu.usbmodem101` on a Mac.

```sh
cd build
python -m esptool --chip esp32s3 -p /dev/ttyACM0 -b 460800 write_flash "@flash_args"
```

With ESP-IDF 5.4 installed you can do the same with `idf.py build` and then `idf.py -p /dev/ttyACM0 flash monitor`.

The USB port disappears while the recorder sleeps. If flashing cannot find it, hold the BOOT button while plugging in the cable, flash, and then press reset.

## Settings

Copy `config.example.txt` to the root of the card, name it `config.txt`, and fill it in. You can change it at any time without rebuilding. Press reset or remove power and put it back after changing the card.

| Key | Meaning |
|-----|---------|
| `wifi1_ssid`, `wifi1_password` | Up to three networks (`wifi1` to `wifi3`). The first one listed that is in range is tried first. Hidden networks are not found. |
| `base_url` | The planner's address, such as `https://planner.example.com`. |
| `upload_key` | Sent as the `X-API-Key` header. |
| `allow_http` | Must be `true` before an `http://` address is accepted. |
| `max_minutes` | Longest recording, 1 to 100. The default is 30. |

The key and the Wi-Fi passwords are stored as plain text on the card, so treat the card like a password.

The server's certificate is checked against the certificate bundle built into ESP-IDF. A self-signed certificate will not be accepted.

If nginx sits in front of the planner, it needs `client_max_body_size 200m;` as described in `zarf/deploy/VPS-SETUP.md`. Without it nginx answers 413, and the recorder takes that to mean the file can never be accepted and moves it to `rejected/`. The planner also gives one request 10 minutes, so a very long recording needs a reasonably fast connection.

## Using it

- Press once to record and press again to stop.
- A press while it is uploading starts a new recording at once. The interrupted upload is sent again later.
- At `max_minutes` the recording stops and is saved.
- After a few idle seconds it sleeps. A press wakes it and starts recording. It takes a fraction of a second to wake, so pause briefly before the first word.
- Plugging in or resetting does not start a recording.

### What the LED means

| LED | Meaning |
|-----|---------|
| Steady | Recording. |
| Slow blink, half a second on and half off | Connecting or uploading. |
| Two short flashes and a pause, for 3 seconds before sleeping | Recordings are saved and waiting for a later upload. |
| Fast blink, for 5 seconds before sleeping | Something needs your attention. See below. |
| Off | Asleep or idle. |

The fast blink means one of these: the card is missing or unreadable, `config.txt` is missing or incomplete, the server refused the upload key, writing a recording failed, or there are files in `rejected/`.

### What is on the card

| Path | Contents |
|------|----------|
| `rec/` | Recordings waiting to be uploaded (`.wav`), and the one being made (`.part`). |
| `rejected/` | Files the server answered 400 or 413 to. They are never deleted. Once you have fixed the cause, move them back to `rec/`. |

A file name holds the time the recording was made and its id, so both survive restarts. A time of all zeros means the clock had not been set yet, and the upload then has no `recorded_at`. The clock is set over Wi-Fi. It survives sleep but not loss of power.

### What happens when things go wrong

| Situation | Result |
|-----------|--------|
| No Wi-Fi, or the server is down | The files stay. It tries again after 1, 2, 4, 8 and 16 minutes, then every 30 minutes. |
| Power lost or reset while recording | At the next start the file's header is repaired and it is uploaded. About the last second or two can be lost. |
| Upload interrupted | The whole file is sent again with the same id, so the planner keeps one copy. |
| Wrong upload key (401) | It stops trying until you next record or reset it. The files stay. |
| The server answers 200 without naming the recording | The file stays. This protects against sign-in pages on public Wi-Fi. |
| Card full | The recording ends and what fitted is kept. |
| Reset caused by low voltage | It does not use Wi-Fi straight away, and waits for the longest retry interval or your next recording. |

A recording that holds no audio at all (power lost within the first instant) is removed.

## Check that it works

1. Put `config.txt` on the card, insert it, and connect USB. To watch the log, run `idf.py monitor` or any serial terminal at 115200.
2. On first power it connects to Wi-Fi to set the clock. The LED blinks slowly and then stops.
3. Press, count to ten, press. The LED is steady while you speak and then blinks slowly.
4. The recording should appear in the planner's Inbox. Play it and listen for gaps, noise and volume. If it is too quiet or distorted, change "Microphone gain" in menuconfig.
5. Look at the log line that starts with `saved`. "dropped chunks" and "DMA overruns" should both be 0. If not, try another card or a larger audio buffer.
6. Turn Wi-Fi off, record, and check that the LED gives two flashes. Turn Wi-Fi on and press reset, or wait for the retry.
7. Unplug the power in the middle of a recording, plug it in again, and check that the recording arrives.
8. Put a wrong `upload_key` in the config and check for the fast blink, with the file still in `rec/`.

## Battery

All figures here are estimates or the maker's figures. None were measured on this firmware.

- Seeed gives about 3 mA in deep sleep for the Sense with its expansion board. On a 500 mAh cell that alone is about 6 days. Removing the camera may lower it.
- Recording probably draws 50 to 100 mA and uploading 100 to 200 mA, with short peaks higher.
- The XIAO charges at about 50 mA (the figure Seeed gives for the plain XIAO ESP32S3), so a 500 mAh cell takes over 10 hours. The red LED shows charging.
- The board cannot measure its battery, so there is no low battery warning. If it stops responding, charge it. Recordings on the card are safe.

## What was tested without hardware

Tested:

- The logic that needs no hardware (in `components/core`) has host tests: WAV header and repair, `config.txt` parsing, file names, recovery of interrupted files, what happens to a file for each server answer, the retry delays, button debouncing, LED patterns and the audio filter. Run them with `make -C test`. They build with `-Wall -Wextra -Werror` and the address and undefined behaviour sanitizers.
- The same tests run on an emulated ESP32-S3 in QEMU against the real FatFs driver, on a partition in flash:

  ```sh
  docker run --rm -v "$PWD":/project -w /project espressif/idf:v5.4.1 test/qemu.sh
  ```

- The firmware builds without warnings. In QEMU it boots as far as starting the SD card, where it stops because QEMU does not emulate that SPI controller.

Not tested at all:

- The microphone, its level and its noise, including noise from Wi-Fi.
- The SD card over SPI, its write speed, and a real power cut during a write. A power cut at a bad moment can damage a FAT filesystem in ways this firmware cannot repair.
- The button, the LED, deep sleep, waking, how much of the first word is lost, and current draw.
- Wi-Fi, the clock, TLS and a real upload to the planner. In particular, whether the recorder sees a 401 or 413 that the server sends before the whole file has arrived. If it does not, the file is kept and retried.
