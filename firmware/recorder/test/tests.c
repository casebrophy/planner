/* Shared by the host build (Makefile) and the QEMU build (qemu_app/), where the
 * file tests run against the real FatFs driver. */
#include <dirent.h>
#include <stdbool.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>

#include "audio_filter.h"
#include "card.h"
#include "config.h"
#include "recording_name.h"
#include "test.h"
#include "ui.h"
#include "upload.h"
#include "wav.h"

int test_failures;
int test_checks;

#define ID_A "0f8fad5b-d9cb-469f-a165-70867728950e"
#define ID_B "7c9e6679-7425-40de-944b-e07fc1f90ae7"
#define ID_C "16fd2706-8baf-433b-82eb-8c7fada847da"
#define STAMPED_A "20261231T235959Z_" ID_A
#define UNSET_B "00000000T000000Z_" ID_B
#define STAMPED_C "20270101T000000Z_" ID_C

static void write_file(const char *path, const void *data, size_t len)
{
    FILE *f = fopen(path, "wb");
    CHECK(f != NULL);
    if (f) {
        CHECK(fwrite(data, 1, len, f) == len);
        fclose(f);
    }
}

static long file_size(const char *path)
{
    struct stat st;
    return stat(path, &st) == 0 ? (long)st.st_size : -1;
}

static uint32_t read_u32(const uint8_t *p)
{
    return p[0] | (uint32_t)p[1] << 8 | (uint32_t)p[2] << 16 | (uint32_t)p[3] << 24;
}

/* Removes every file in a directory, so each test starts empty. */
static void empty_dir(const char *path)
{
    for (;;) {
        DIR *dir = opendir(path);
        if (!dir) {
            return;
        }
        struct dirent *e;
        char file[CARD_PATH_MAX + 256] = "";
        while ((e = readdir(dir)) != NULL) {
            if (e->d_name[0] != '.') {
                snprintf(file, sizeof file, "%s/%s", path, e->d_name);
                break;
            }
        }
        closedir(dir);
        if (!file[0] || unlink(file) != 0) {
            return;
        }
    }
}

static card_t new_card(const char *root)
{
    card_t card;
    CHECK(card_init(&card, root));
    empty_dir(card.rec_dir);
    empty_dir(card.rejected_dir);
    return card;
}

static void add_file(const card_t *card, const char *name, size_t len)
{
    static uint8_t bytes[4096];
    char path[CARD_PATH_MAX];
    CHECK(len <= sizeof bytes);
    for (size_t i = 0; i < len; i++) {
        bytes[i] = (uint8_t)(i * 7);
    }
    card_path(card, name, path);
    write_file(path, bytes, len);
}

static bool in_rec(const card_t *card, const char *name)
{
    char path[CARD_PATH_MAX];
    card_path(card, name, path);
    return file_size(path) >= 0;
}

static void test_wav_header(void)
{
    uint8_t h[WAV_HEADER_BYTES];
    wav_header(h, 32000);
    CHECK(memcmp(h, "RIFF", 4) == 0);
    CHECK(read_u32(h + 4) == 32036);
    CHECK(memcmp(h + 8, "WAVEfmt ", 8) == 0);
    CHECK(h[20] == 1 && h[22] == 1);
    CHECK(read_u32(h + 24) == 16000);
    CHECK(read_u32(h + 28) == 32000);
    CHECK(h[32] == 2 && h[34] == 16);
    CHECK(memcmp(h + 36, "data", 4) == 0);
    CHECK(read_u32(h + 40) == 32000);

    CHECK(wav_data_bytes(0) == 0);
    CHECK(wav_data_bytes(44) == 0);
    CHECK(wav_data_bytes(45) == 0);
    CHECK(wav_data_bytes(46) == 2);
    CHECK(wav_data_bytes(1047) == 1002);
}

static void test_wav_repair(const char *dir)
{
    char path[CARD_PATH_MAX];
    snprintf(path, sizeof path, "%s/r.wav", dir);

    /* A power cut leaves the placeholder header and an odd number of bytes. */
    uint8_t data[1001];
    memset(data, 0x11, sizeof data);
    wav_header(data, 0);
    write_file(path, data, sizeof data);
    CHECK(wav_repair(path) == WAV_REPAIRED);
    CHECK(file_size(path) == 1001);

    uint8_t back[1001];
    FILE *f = fopen(path, "rb");
    CHECK(f && fread(back, 1, sizeof back, f) == sizeof back);
    if (f) {
        fclose(f);
    }
    CHECK(read_u32(back + 40) == 956);
    CHECK(read_u32(back + 4) == 992);
    CHECK(memcmp(back + 44, data + 44, sizeof data - 44) == 0);

    /* A header that never reached the card is rebuilt too. */
    memset(data, 0, sizeof data);
    write_file(path, data, 100);
    CHECK(wav_repair(path) == WAV_REPAIRED);

    write_file(path, data, 44);
    CHECK(wav_repair(path) == WAV_NO_AUDIO);
    write_file(path, data, 0);
    CHECK(wav_repair(path) == WAV_NO_AUDIO);
    unlink(path);
    CHECK(wav_repair(path) == WAV_IO_ERROR);
}

static void test_config(void)
{
    recorder_config_t c;
    char err[80];

    config_parse("\xef\xbb\xbf# comment\r\n"
                 "wifi1_ssid = Home Network \r\n"
                 "wifi1_password=#a = b#\r\n"
                 "\r\n"
                 "wifi3_ssid=Phone\r\n"
                 "base_url=https://planner.example.com//\r\n"
                 "upload_key=abc123\r\n"
                 "max_minutes=45",
                 30, &c, err, sizeof err);
    CHECK(err[0] == '\0');
    CHECK(strcmp(c.networks[0].ssid, "Home Network") == 0);
    CHECK(strcmp(c.networks[0].password, "#a = b#") == 0);
    CHECK(c.networks[1].ssid[0] == '\0');
    CHECK(strcmp(c.networks[2].ssid, "Phone") == 0);
    CHECK(strcmp(c.base_url, "https://planner.example.com") == 0);
    CHECK(strcmp(c.upload_key, "abc123") == 0);
    CHECK(!c.allow_http);
    CHECK(c.max_minutes == 45);
    CHECK(config_can_upload(&c, err, sizeof err));

    config_parse("", 30, &c, err, sizeof err);
    CHECK(c.max_minutes == 30);
    CHECK(!config_can_upload(&c, err, sizeof err));
    CHECK(strcmp(err, "no wifi network") == 0);

    config_parse("wifi1_ssid=a\nbase_url=http://10.0.0.2:8080\nupload_key=k\n", 30, &c, err,
                 sizeof err);
    CHECK(!config_can_upload(&c, err, sizeof err));
    c.allow_http = true;
    CHECK(config_can_upload(&c, err, sizeof err));
    strcpy(c.base_url, "planner.example.com");
    CHECK(!config_can_upload(&c, err, sizeof err));
    strcpy(c.base_url, "https:");
    CHECK(!config_can_upload(&c, err, sizeof err));
    strcpy(c.base_url, "https://x");
    c.upload_key[0] = '\0';
    CHECK(!config_can_upload(&c, err, sizeof err));

    config_parse("allow_http=yes\nwifi4_ssid=x\n", 30, &c, err, sizeof err);
    CHECK(!c.allow_http);
    CHECK(strncmp(err, "line 1:", 7) == 0);

    static const char *bad[] = {"nonsense", "max_minutes=0", "max_minutes=101", "max_minutes=5x",
                                "max_minutes=", "wifi1_psk=x", "a_very_long_setting_name_here=1",
                                "wifi1_ssid=123456789012345678901234567890123"};
    for (size_t i = 0; i < sizeof bad / sizeof bad[0]; i++) {
        config_parse(bad[i], 30, &c, err, sizeof err);
        CHECK(err[0] != '\0');
        CHECK(c.max_minutes == 30);
        CHECK(c.networks[0].ssid[0] == '\0');
    }

    char long_line[400];
    memset(long_line, 'v', sizeof long_line - 1);
    memcpy(long_line, "upload_key=", 11);
    long_line[sizeof long_line - 1] = '\0';
    config_parse(long_line, 30, &c, err, sizeof err);
    CHECK(c.upload_key[0] == '\0' && err[0] != '\0');
}

static void test_names(void)
{
    uint8_t random[16];
    memset(random, 0xff, sizeof random);
    char uuid[UUID_CHARS + 1];
    uuid_format(random, uuid);
    CHECK(strcmp(uuid, "ffffffff-ffff-4fff-bfff-ffffffffffff") == 0);

    char name[NAME_MAX_BYTES], back[UUID_CHARS + 1], at[21];
    name_make(name, (time_t)1798761599, ID_A, NAME_DONE_EXT);
    CHECK(strcmp(name, STAMPED_A ".wav") == 0);
    CHECK(name_matches(name, NAME_DONE_EXT));
    CHECK(!name_matches(name, NAME_PART_EXT));
    name_uuid(name, back);
    CHECK(strcmp(back, ID_A) == 0);
    CHECK(name_recorded_at(name, at));
    CHECK(strcmp(at, "2026-12-31T23:59:59Z") == 0);

    name_make(name, (time_t)12, ID_B, NAME_PART_EXT);
    CHECK(strcmp(name, UNSET_B ".part") == 0);
    CHECK(!name_recorded_at(name, at));

    CHECK(!name_matches("notes.wav", NAME_DONE_EXT));
    CHECK(!name_matches("._" STAMPED_A ".wav", NAME_DONE_EXT));
    CHECK(!name_matches(STAMPED_A ".wav.bak", NAME_DONE_EXT));
    CHECK(!name_matches("20261231T235959Z-" ID_A ".wav", NAME_DONE_EXT));
}

static void test_card(const char *root)
{
    card_t card = new_card(root);
    char name[NAME_MAX_BYTES];

    add_file(&card, STAMPED_A ".part", 1000);
    add_file(&card, UNSET_B ".part", 44);
    add_file(&card, STAMPED_C ".part", 0);
    add_file(&card, "mine.txt", 10);
    CHECK(card_recover(&card) == 0);
    CHECK(in_rec(&card, STAMPED_A ".wav"));
    CHECK(!in_rec(&card, STAMPED_A ".part"));
    CHECK(!in_rec(&card, UNSET_B ".part"));
    CHECK(!in_rec(&card, STAMPED_C ".part"));
    CHECK(in_rec(&card, "mine.txt"));
    CHECK(card_waiting_count(&card) == 1);

    add_file(&card, STAMPED_C ".wav", 100);
    add_file(&card, UNSET_B ".wav", 100);
    CHECK(card_next(&card, "", name) && strcmp(name, UNSET_B ".wav") == 0);
    CHECK(card_next(&card, name, name) && strcmp(name, STAMPED_A ".wav") == 0);
    CHECK(card_next(&card, name, name) && strcmp(name, STAMPED_C ".wav") == 0);
    CHECK(!card_next(&card, name, name));

    CHECK(card_reject(&card, STAMPED_C ".wav"));
    CHECK(card_rejected_count(&card) == 1);
    CHECK(card_delete(&card, UNSET_B ".wav"));
    CHECK(card_waiting_count(&card) == 1);
}

/* A server that answers from a script. */
typedef struct {
    upload_response_t answers[8];
    int calls;
    int abort_after; /* calls before an abort is reported, or -1 */
    char last_url[320];
} fake_server_t;

static upload_response_t fake_post(void *ctx, const char *url, const char *path)
{
    fake_server_t *s = ctx;
    CHECK(file_size(path) > 0);
    snprintf(s->last_url, sizeof s->last_url, "%s", url);
    return s->answers[s->calls++];
}

static bool fake_abort(void *ctx)
{
    fake_server_t *s = ctx;
    return s->abort_after >= 0 && s->calls >= s->abort_after;
}

static batch_result_t run_batch(const card_t *card, fake_server_t *server, int *stored)
{
    upload_transport_t t = {fake_post, fake_abort, server};
    return upload_batch(card, "https://p.example", &t, stored);
}

static card_t card_with_three(const char *root)
{
    card_t card = new_card(root);
    add_file(&card, UNSET_B ".wav", 100);
    add_file(&card, STAMPED_A ".wav", 100);
    add_file(&card, STAMPED_C ".wav", 100);
    return card;
}

#define OK_ANSWER {200, true}

static void test_upload_batch(const char *root)
{
    int stored;

    card_t card = card_with_three(root);
    fake_server_t all_ok = {{OK_ANSWER, OK_ANSWER, OK_ANSWER}, 0, -1, ""};
    CHECK(run_batch(&card, &all_ok, &stored) == BATCH_DONE);
    CHECK(stored == 3 && card_waiting_count(&card) == 0);
    CHECK(strcmp(all_ok.last_url, "https://p.example/api/v1/recordings?id=" ID_C
                                  "&recorded_at=2027-01-01T00:00:00Z") == 0);

    /* Rejected files are kept aside; a server error does not block the rest. */
    card = card_with_three(root);
    fake_server_t mixed = {{{400, false}, {500, false}, OK_ANSWER}, 0, -1, ""};
    CHECK(run_batch(&card, &mixed, &stored) == BATCH_RETRY);
    CHECK(stored == 1 && card_rejected_count(&card) == 1);
    CHECK(card_waiting_count(&card) == 1 && in_rec(&card, STAMPED_A ".wav"));

    card = card_with_three(root);
    fake_server_t too_big = {{{413, false}, OK_ANSWER, OK_ANSWER}, 0, -1, ""};
    CHECK(run_batch(&card, &too_big, &stored) == BATCH_DONE);
    CHECK(card_rejected_count(&card) == 1 && stored == 2);

    card = card_with_three(root);
    fake_server_t bad_key = {{{401, false}}, 0, -1, ""};
    CHECK(run_batch(&card, &bad_key, &stored) == BATCH_BAD_KEY);
    CHECK(bad_key.calls == 1 && card_waiting_count(&card) == 3);
    CHECK(strcmp(bad_key.last_url, "https://p.example/api/v1/recordings?id=" ID_B) == 0);

    card = card_with_three(root);
    fake_server_t offline = {{{0, false}}, 0, -1, ""};
    CHECK(run_batch(&card, &offline, &stored) == BATCH_RETRY);
    CHECK(offline.calls == 1 && card_waiting_count(&card) == 3);

    /* A sign-in page answering 200 deletes nothing. */
    card = card_with_three(root);
    fake_server_t portal = {{{200, false}, {200, false}, {200, false}}, 0, -1, ""};
    CHECK(run_batch(&card, &portal, &stored) == BATCH_RETRY);
    CHECK(stored == 0 && card_waiting_count(&card) == 3);

    card = card_with_three(root);
    fake_server_t pressed = {{OK_ANSWER, {0, false}}, 0, 2, ""};
    CHECK(run_batch(&card, &pressed, &stored) == BATCH_ABORTED);
    CHECK(stored == 1 && card_waiting_count(&card) == 2);
}

static void test_classify_and_backoff(void)
{
    static const int later[] = {0, 201, 204, 301, 302, 403, 404, 408, 429, 500, 502, 503};
    for (size_t i = 0; i < sizeof later / sizeof later[0]; i++) {
        CHECK(upload_classify((upload_response_t){later[i], true}) == UPLOAD_LATER);
    }
    CHECK(upload_classify((upload_response_t){200, true}) == UPLOAD_STORED);
    CHECK(upload_classify((upload_response_t){400, false}) == UPLOAD_REJECTED);
    CHECK(upload_classify((upload_response_t){413, false}) == UPLOAD_REJECTED);
    CHECK(upload_classify((upload_response_t){401, false}) == UPLOAD_BAD_KEY);

    const char *sent = "https://p.example/api/v1/recordings?id=" ID_A;
    CHECK(upload_body_confirms("{\"id\":\"" ID_A "\",\"status\":\"pending\"}", sent));
    CHECK(!upload_body_confirms("{\"id\":\"" ID_B "\"}", sent));
    CHECK(!upload_body_confirms("<a href=\"/login?next=recordings?id=" ID_A "\">", sent));
    CHECK(!upload_body_confirms("", sent));
    CHECK(!upload_body_confirms("{}", "https://p.example/"));

    char url[40];
    CHECK(!upload_url(url, sizeof url, "https://p.example", STAMPED_A ".wav"));

    CHECK(backoff_seconds(0, 1800) == 60);
    CHECK(backoff_seconds(1, 1800) == 60);
    CHECK(backoff_seconds(2, 1800) == 120);
    CHECK(backoff_seconds(5, 1800) == 960);
    CHECK(backoff_seconds(6, 1800) == 1800);
    CHECK(backoff_seconds(4000000000u, 1800) == 1800);
    CHECK(backoff_seconds(3, 30) == 30);
}

static void test_button_and_led(void)
{
    button_t b;
    button_init(&b, false);
    CHECK(!button_update(&b, true, 100));
    CHECK(!button_update(&b, false, 110)); /* bounce */
    CHECK(!button_update(&b, true, 120));
    CHECK(!button_update(&b, true, 140));
    CHECK(button_update(&b, true, 150));
    CHECK(!button_update(&b, true, 500));
    CHECK(!button_update(&b, false, 600));
    CHECK(!button_update(&b, false, 700));
    CHECK(!button_update(&b, true, 800));
    CHECK(button_update(&b, true, 830));

    /* Held from the press that woke the device. */
    button_init(&b, true);
    CHECK(!button_update(&b, true, 1000));
    CHECK(!button_update(&b, false, 1100));
    CHECK(!button_update(&b, false, 1200));
    CHECK(!button_update(&b, true, 1300));
    CHECK(button_update(&b, true, 1330));

    CHECK(!led_is_on(LED_OFF, 0));
    CHECK(led_is_on(LED_RECORDING, 777));
    CHECK(led_is_on(LED_UPLOADING, 0) && !led_is_on(LED_UPLOADING, 600));
    CHECK(led_is_on(LED_WAITING, 50) && !led_is_on(LED_WAITING, 150));
    CHECK(led_is_on(LED_WAITING, 300) && !led_is_on(LED_WAITING, 900));
    CHECK(led_is_on(LED_ERROR, 50) && !led_is_on(LED_ERROR, 150));
}

static void test_audio_filter(void)
{
    audio_filter_t f = {0};
    int16_t s[4000];
    for (int i = 0; i < 4000; i++) {
        s[i] = 1000;
    }
    audio_filter(&f, s, 4000, 4);
    CHECK(s[0] == 4000);
    CHECK(s[3999] >= -4 && s[3999] <= 4); /* the offset is gone */

    audio_filter_t g = {0};
    int16_t loud[2] = {32767, -32768};
    audio_filter(&g, loud, 2, 8);
    CHECK(loud[0] == INT16_MAX && loud[1] == INT16_MIN);
}

int run_tests(const char *dir)
{
    test_wav_header();
    test_wav_repair(dir);
    test_config();
    test_names();
    test_card(dir);
    test_upload_batch(dir);
    test_classify_and_backoff();
    test_button_and_led();
    test_audio_filter();
    printf("%d checks, %d failures\n", test_checks, test_failures);
    return test_failures;
}
