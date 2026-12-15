package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

/*
	2     5
. . # . . # 0
. . . . . . 1
. . . . . . 2
. . # . . # 3

*/

func readFile(path string) ([][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data := make([][]string, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())
		textList := strings.Split(text, "")
		data = append(data, textList)

	}
	return data, nil
}

// puzzle 1 solution
func getNumSquares(data [][]string) int {
	numSquares := 0

	for rowIdx, row := range data {
		for topLeft := 0; topLeft < len(data[rowIdx])-1; topLeft++ {
			for topRight := topLeft + 1; topRight < len(data[rowIdx]); topRight++ {
				if row[topLeft] == "#" && row[topRight] == "#" {
					bottomIdx := rowIdx + (topRight - topLeft)
					if bottomIdx >= len(data[0]) {
						continue
					}
					if data[bottomIdx][topLeft] == "#" && data[bottomIdx][topRight] == "#" {
						numSquares++
					}
				}
			}
		}
	}

	return numSquares

}

// puzzle 2 solution
func getNumRotatedSquares(data [][]string) int {
	return len(data)
}

func main() {
	data, err := readFile("puzzle1.in")
	if err != nil {
		panic(err)
	}

	fmt.Println("Number of squares:", getNumSquares(data))
	fmt.Println("Number of rotated squares:", getNumRotatedSquares(data))
}
