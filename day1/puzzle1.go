package main

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("puzzle1.in")
	if err != nil {
		log.Fatal(err)
	}

	counts := make(map[int]int)

	lines := strings.SplitSeq(strings.TrimSpace(string(data)), "\n")
	for boxId := range lines {
		id, err := strconv.Atoi(boxId)
		if err != nil {
			log.Fatal(err)
		}
		counts[id]++
	}

	boxIds := slices.Collect(maps.Keys(counts))

	slices.SortFunc(boxIds, func(a, b int) int {
		if n := cmp.Compare(counts[b], counts[a]); n != 0 {
			return n
		}
		return cmp.Compare(b, a)
	})

	fmt.Println("most common", boxIds[0]*boxIds[1]*boxIds[2])
	fmt.Println("least common", boxIds[len(boxIds)-1]*boxIds[len(boxIds)-2]*boxIds[len(boxIds)-3])

}
