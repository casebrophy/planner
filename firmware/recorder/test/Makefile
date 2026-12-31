# Host tests for the hardware-free code. Run with: make -C test
CORE := ../components/core
CFLAGS := -std=gnu11 -g -Wall -Wextra -Werror -fsanitize=address,undefined \
          -fno-sanitize-recover=all -I$(CORE)/include -I.

test: build/tests
	./build/tests

build/tests: tests.c host_main.c test.h $(wildcard $(CORE)/src/*.c $(CORE)/include/*.h)
	mkdir -p build
	$(CC) $(CFLAGS) -o $@ tests.c host_main.c $(CORE)/src/*.c

clean:
	rm -rf build

.PHONY: test clean
