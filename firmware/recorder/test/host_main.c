#include <stdlib.h>

#include "test.h"

int main(void)
{
    char dir[] = "/tmp/recorder-test-XXXXXX";
    if (!mkdtemp(dir)) {
        perror("mkdtemp");
        return 1;
    }
    int failures = run_tests(dir);
    char cmd[64];
    snprintf(cmd, sizeof cmd, "rm -rf %s", dir);
    if (system(cmd) != 0) {
        return 1;
    }
    return failures != 0;
}
