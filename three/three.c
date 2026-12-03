#include <stdio.h>

int main(int argc, char* argv[]) 
{
    if (argc != 2) {
        printf("Incorrect number of arguments.\n");
        return 1;
    }

    FILE *fp = fopen(argv[1], "r");
    if (fp == NULL) {
        printf("Unable to open file.\n");
        return 1;
    }
    
    // count characters in first row
    int width = 0;
    char ch = fgetc(fp);
    while (ch != '\n' && ch != EOF) { 
        width++; 
        ch = fgetc(fp);
    }
    rewind(fp);
    
    // count rows
    int height = 0;
    char buffer[width + 2];
    while (fgets(buffer, sizeof(buffer), fp)) {
        height++;
    }
    rewind(fp);
    
    // create grid
    char grid[height][width + 2];
    int i = 0;
    while (fgets(grid[i], sizeof(grid[i]), fp)) {
        i++;
    }
    fclose(fp);
    
    // count squares
    int count = 0;
    // loop over possible square sizes
    int size;
    int j;
    for (size = 1; size < width; size++) {
        // scan square across grid
        for (i = 0; i < height - size; i++) {  
            for (j = 0; j < width - size; j++) {
                // check for trees
                int t = i;
                int b = i + size;
                int l = j;
                int r = j + size;
                if (grid[t][l] == '#' && grid[t][r] == '#' && grid[b][l] == '#' && grid[b][r] == '#') {
                    count++;
                }
            }
        }
    }
    printf("Count: %d", count);
    return 0;
}
