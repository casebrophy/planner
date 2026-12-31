#pragma once

#include <stdio.h>

extern int test_failures;
extern int test_checks;

#define CHECK(cond)                                                \
    do {                                                           \
        test_checks++;                                             \
        if (!(cond)) {                                             \
            test_failures++;                                       \
            printf("FAIL %s:%d: %s\n", __FILE__, __LINE__, #cond); \
        }                                                          \
    } while (0)

/* Runs every test with scratch files under dir. Returns the number of failures. */
int run_tests(const char *dir);
