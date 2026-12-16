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
			(0, 4)
		. . . . # . .
		. . . . . . .
(2, 0)	# . . . . . .
		. . . . . . .
		. . . . . . # (4, 6)
		. . . . . . .
		. . # . . . .
			(6, 2)
row Offset = 4, colOffset = 2 -> add colOffset to rowIdx & subtract rowOffset from colIdx
subtract rowOffset from rowIdx & subtract colOffset from colIndex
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

func getClockwiseNext(rowIdx, colIdx, rowOffset, colOffset, n, m int) (int, int, error) {
	// fmt.Printf("intial point: %v %v \n", rowIdx, colIdx)
	// fmt.Printf("offsets: row %v col %v \n", rowOffset, colOffset)
	newRowIdx := rowIdx + colOffset
	newColIdx := colIdx + rowOffset

	if newRowIdx >= 0 && newRowIdx < n && newColIdx >= 0 && newColIdx < m {
		return newRowIdx, newColIdx, nil
	}

	return -1, -1, fmt.Errorf("New coordinate Out of Bounds (%v, %v)", newRowIdx, newColIdx)
}

// puzzle 2 solution
func getNumRotatedSquares(data [][]string) int {
	numSquares := 0
	n, m := len(data), len(data[0])
	for rowIdx, row := range data {
		for colIdx, point := range row {
			if point == "." {
				continue
			}
			// fmt.Println("considering", rowIdx, colIdx)
			for newColIdx := colIdx + 1; newColIdx < m; newColIdx++ {
				for newRowIdx := rowIdx; newRowIdx < n; newRowIdx++ {
					if data[newRowIdx][newColIdx] == "." {
						continue
					}
					// fmt.Println("points:", newRowIdx, newColIdx)
					rowOffset := newRowIdx - rowIdx
					colOffset := newColIdx - colIdx
					bottomRightRow, bottomRightCol, err := getClockwiseNext(
						newRowIdx, newColIdx, -rowOffset, colOffset, n, m)
					if err != nil || data[bottomRightRow][bottomRightCol] == "." {
						continue
					}
					// fmt.Println("bottom right", bottomRightRow, bottomRightCol)
					bottomLeftRow, bottomLeftCol, err := getClockwiseNext(
						bottomRightRow, bottomRightCol, -colOffset, -rowOffset, n, m)
					if err != nil || data[bottomLeftRow][bottomLeftCol] == "." {
						continue
					}
					numSquares++
				}
			}
		}
	}

	return numSquares
}

func main() {
	data, err := readFile("puzzle1.in")
	if err != nil {
		panic(err)
	}

	fmt.Println("Number of squares:", getNumSquares(data))
	fmt.Println("Number of rotated squares:", getNumRotatedSquares(data))
}
