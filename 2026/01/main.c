#include <stdio.h>
#include <limits.h>
#include <string.h>

#define COUNTS_LENGTH 1000
#define MAXES 3
#define MINS 3

/* Return the index of the maxmimum element of an array */
int max(int *n, size_t length)
{
    int m = -1;
    for (int i = 0; i < length; i++)
        if (m == -1 || n[i] > n[m])
            m = i;
    return m;
}

/* Return the index of the minimum element of an array */
int min(int *n, size_t length)
{
    int m = -1;
    for (int i = 0; i < length; i++)
        if (m == -1 || n[i] < n[m])
            m = i;
    return m;
}

int main(int argc, char *argv[])
{
    FILE *fp;
    int id;
    int counts[COUNTS_LENGTH] = { 0 };
    int counts_copy[COUNTS_LENGTH];
    int p;

    if (argc <= 1)
        return 1;

    if ((fp = fopen(argv[1], "r")) == NULL)
        return 1;
    while (fscanf(fp, "%d", &id) == 1)
        counts[id]++;
    if (fclose(fp) < 0)
        return 1;

    memcpy(counts_copy, counts, sizeof(counts_copy));
    p = 1;
    for (int i = 0; i < MAXES; i++) {
        int m = max(counts_copy, COUNTS_LENGTH);
        p *= m;
        counts_copy[m] = 0;
    }
    printf("Product of maxes: %d\n", p);

    for (int i = 0; i < COUNTS_LENGTH; i++)
        if (counts[i] == 0)
            counts[i] = INT_MAX;
    p = 1;
    for (int i = 0; i < MINS; i++) {
        int m = min(counts, COUNTS_LENGTH);
        p *= m;
        counts[m] = INT_MAX;
    }
    printf("Product of mins: %d\n", p);

    return 0;
}
