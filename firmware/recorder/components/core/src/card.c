#include "card.h"

#include <dirent.h>
#include <errno.h>
#include <stdio.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>

#include "wav.h"

static bool make_dir(const char *path)
{
    return mkdir(path, 0775) == 0 || errno == EEXIST;
}

bool card_init(card_t *card, const char *root)
{
    snprintf(card->rec_dir, sizeof card->rec_dir, "%s/rec", root);
    snprintf(card->rejected_dir, sizeof card->rejected_dir, "%s/rejected", root);
    return make_dir(card->rec_dir) && make_dir(card->rejected_dir);
}

void card_path(const card_t *card, const char *name, char out[CARD_PATH_MAX])
{
    snprintf(out, CARD_PATH_MAX, "%s/%s", card->rec_dir, name);
}

bool card_finalize(const card_t *card, const char *part_name)
{
    char part[CARD_PATH_MAX], done[CARD_PATH_MAX];
    card_path(card, part_name, part);

    switch (wav_repair(part)) {
    case WAV_NO_AUDIO:
        return unlink(part) == 0;
    case WAV_IO_ERROR:
        return false;
    case WAV_REPAIRED:
        break;
    }

    snprintf(done, sizeof done, "%s/%.*s%s", card->rec_dir, NAME_STEM_CHARS, part_name,
             NAME_DONE_EXT);
    return rename(part, done) == 0;
}

/* Smallest name in dir with this extension that sorts after `after`. */
static bool next_name(const char *dir_path, const char *ext, const char *after,
                      char out[NAME_MAX_BYTES])
{
    DIR *dir = opendir(dir_path);
    if (!dir) {
        return false;
    }
    char best[NAME_MAX_BYTES] = ""; /* out may be the same buffer as after */
    struct dirent *entry;
    while ((entry = readdir(dir)) != NULL) {
        const char *name = entry->d_name;
        if (name_matches(name, ext) && strcmp(name, after) > 0 &&
            (!best[0] || strcmp(name, best) < 0)) {
            strcpy(best, name);
        }
    }
    closedir(dir);
    if (!best[0]) {
        return false;
    }
    strcpy(out, best);
    return true;
}

static int count_names(const char *dir_path, const char *ext)
{
    DIR *dir = opendir(dir_path);
    if (!dir) {
        return 0;
    }
    int count = 0;
    struct dirent *entry;
    while ((entry = readdir(dir)) != NULL) {
        count += name_matches(entry->d_name, ext);
    }
    closedir(dir);
    return count;
}

int card_recover(const card_t *card)
{
    /* Walking by name means the directory is not changed while it is open. */
    char name[NAME_MAX_BYTES], after[NAME_MAX_BYTES] = "";
    int failed = 0;
    while (next_name(card->rec_dir, NAME_PART_EXT, after, name)) {
        failed += !card_finalize(card, name);
        strcpy(after, name);
    }
    return failed;
}

bool card_next(const card_t *card, const char *after, char out[NAME_MAX_BYTES])
{
    return next_name(card->rec_dir, NAME_DONE_EXT, after, out);
}

int card_waiting_count(const card_t *card)
{
    return count_names(card->rec_dir, NAME_DONE_EXT);
}

int card_rejected_count(const card_t *card)
{
    return count_names(card->rejected_dir, NAME_DONE_EXT);
}

bool card_delete(const card_t *card, const char *name)
{
    char path[CARD_PATH_MAX];
    card_path(card, name, path);
    return unlink(path) == 0;
}

bool card_reject(const card_t *card, const char *name)
{
    char from[CARD_PATH_MAX], to[CARD_PATH_MAX];
    card_path(card, name, from);
    snprintf(to, sizeof to, "%s/%s", card->rejected_dir, name);
    return rename(from, to) == 0;
}
