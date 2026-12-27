#include <stdio.h>

static volatile int total;

static void step(void) {
    int value = 1 + 2;
    total += value;
}

int main(void) {
    for (int count = 0; count < 20000; count++) {
        step();
    }
    printf("done %d\n", total);
    return 0;
}
