package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"time"

	u "github.com/adde/advent-of-code/utils"
)

func main() {
	startTime := time.Now()
	lines := u.ReadLines("input.txt")

	partOne, partTwo := 0, 0
	ids := make(map[int]int)

	for _, line := range lines {
		id := u.ToInt(line)

		if _, exists := ids[id]; !exists {
			ids[id] = 1
		} else {
			ids[id]++
		}
	}

	keys := slices.Collect(maps.Keys(ids))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(ids[b], ids[a])
	})

	partOne = keys[0] * keys[1] * keys[2]
	partTwo = keys[len(keys)-1] * keys[len(keys)-2] * keys[len(keys)-3]

	fmt.Println("\nPart one:", partOne)
	fmt.Println("Part two:", partTwo)
	fmt.Printf("\nExecution time: %s\n\n", time.Since(startTime))
}
