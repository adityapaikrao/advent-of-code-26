package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

/*
r o y g b v
0 1 2 3 4 5

(end - start + N) % N


   vrvbvg -> rvvvbg

r
distance


*/

// puzzle 1 solution
func calculateDist(program string, N int) int {
	posMap := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	distance := 0

	prev := 'r'
	for _, char := range program {
		if char == prev {
			distance += N
		} else {
			distance += (posMap[char] - posMap[prev] + N) % N
		}
		prev = char
	}

	return distance
}

// puzzle 2 solution
func getMaxDist(program string, N int) int {
	distance := 0
	posMap := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	posIdx := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	posCounts := make(map[rune]int, 0)

	for _, char := range program {
		posCounts[char]++
	}

	prev := 'r'
	for range len(program) {
		for i := 6; i > 0; i-- {
			nextChar := posIdx[(posMap[prev]+i)%N]
			if posCounts[nextChar] > 0 {
				distance += i
				posCounts[nextChar]--
				prev = nextChar
				break
			}
		}
	}
	return distance

}

func main() {
	data, err := os.ReadFile("puzzle1.in")
	if err != nil {
		log.Fatal(err)
	}
	program := strings.TrimSpace(string(data))

	// program = "roygbvroygbvroygbv"
	fmt.Println("distance with current program:", calculateDist(program, 6))
	fmt.Println("max distance after re-arranging:", getMaxDist(program, 6))

}
