package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	file, _ := os.Open("input.txt")
	reader := bufio.NewScanner(file)

	strBuilder := strings.Builder{}
	for reader.Scan() {
		strBuilder.WriteString(reader.Text())
		strBuilder.WriteString("\n")
	}

	grid := createGrid(strBuilder.String())
	// 	strGrid := `#.#.#
	// .....
	// #.#.#
	// .....
	// #.#.#`
	// 	strGrid := `#####
	// #####
	// #####
	// #####
	// #####`
	count, count2, rotateCount := findSquares(grid)
	fmt.Println(count)
	fmt.Println(count2)
	fmt.Println(rotateCount)

}

func createGrid(gridString string) [][]rune {
	grid := [][]rune{}
	grid = append(grid, []rune{})
	i := 0
	for _, char := range gridString {
		if char == '\n' {
			i++
			grid = append(grid, []rune{})
			continue
		}
		grid[i] = append(grid[i], char)
	}
	return grid[:len(grid)-1]
}

func stringCoordinate(i, j int) string {
	return fmt.Sprintf("%d,%d", i, j)
}

func parseCoordinate(coordinate string) (int, int) {
	coords := strings.Split(coordinate, ",")
	i, _ := strconv.Atoi(coords[0])
	j, _ := strconv.Atoi(coords[1])

	return i, j
}

func squareKey(coordinates [][]int) string {
	sort.Slice(coordinates, func(i, j int) bool {
		if coordinates[i][0] == coordinates[j][0] {
			return coordinates[i][1] < coordinates[j][1]
		}
		return coordinates[i][0] < coordinates[j][0]
	})

	builder := strings.Builder{}
	for _, xy := range coordinates {
		builder.WriteString(fmt.Sprintf("(%d,%d)", xy[0], xy[1]))
	}

	return builder.String()

}

func findSquares(grid [][]rune) (int, int, int) {
	maxCoord := len(grid)

	count := 0
	rotateCount := 0
	treeCoordinates := map[string]struct{}{}
	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == '#' {
				// the other traversal is unnecessary, this one is all we need
				// assumption that we only count a coordinate as the top left corner
				for size := 1; i+size < len(grid) && j+size < len(grid[i]); size++ {
					if grid[i+size][j] == '#' && grid[i][j+size] == '#' && grid[i+size][j+size] == '#' {
						count++
					}
				}

				for size := 1; i+size < len(grid); size++ {
					for sizeDown := 0; j+size+sizeDown < len(grid[i+size]) && i-sizeDown >= 0; sizeDown++ {
						if grid[i+size][j+sizeDown] == '#' && grid[i+size-sizeDown][j+size+sizeDown] == '#' && grid[i-sizeDown][j+size] == '#' {
							rotateCount++
						}
					}
				}

				treeCoordinates[stringCoordinate(i, j)] = struct{}{}
			}
		}
	}

	foundSquares := map[string]struct{}{}
	for coord := range treeCoordinates {
		i, j := parseCoordinate(coord)
		left, right := i, i
		up, down := j, j

		for right < maxCoord {
			right++
			size := right - i
			_, ok := treeCoordinates[stringCoordinate(right, j)]
			if ok {
				if j+size < maxCoord {
					_, checkCorner1 := treeCoordinates[stringCoordinate(right, j+size)]
					_, checkCorner2 := treeCoordinates[stringCoordinate(i, j+size)]

					if checkCorner1 && checkCorner2 {
						foundSquares[squareKey([][]int{{i, j}, {right, j}, {right, j + size}, {i, j + size}})] = struct{}{}
					}
				}

				if j-size >= 0 {
					_, checkCorner1 := treeCoordinates[stringCoordinate(right, j-size)]
					_, checkCorner2 := treeCoordinates[stringCoordinate(i, j-size)]

					if checkCorner1 && checkCorner2 {
						foundSquares[squareKey([][]int{{i, j}, {right, j}, {right, j - size}, {i, j - size}})] = struct{}{}
					}
				}
			}
		}

		for left >= 0 {
			left--
			size := i - left
			_, ok := treeCoordinates[stringCoordinate(left, j)]
			if ok {
				if j+size < maxCoord {
					_, checkCorner1 := treeCoordinates[stringCoordinate(left, j+size)]
					_, checkCorner2 := treeCoordinates[stringCoordinate(i, j+size)]

					if checkCorner1 && checkCorner2 {
						foundSquares[squareKey([][]int{{i, j}, {left, j}, {left, j + size}, {i, j + size}})] = struct{}{}
					}
				}

				if j-size >= 0 {
					_, checkCorner1 := treeCoordinates[stringCoordinate(left, j-size)]
					_, checkCorner2 := treeCoordinates[stringCoordinate(i, j-size)]

					if checkCorner1 && checkCorner2 {
						foundSquares[squareKey([][]int{{i, j}, {left, j}, {left, j - size}, {i, j - size}})] = struct{}{}
					}
				}
			}
		}

		for down < maxCoord {
			down++
			size := down - j
			_, ok := treeCoordinates[stringCoordinate(i, down)]
			if ok {
				if i+size < maxCoord {
					_, checkCorner1 := treeCoordinates[stringCoordinate(i+size, down)]
					_, checkCorner2 := treeCoordinates[stringCoordinate(i+size, j)]

					if checkCorner1 && checkCorner2 {
						foundSquares[squareKey([][]int{{i, j}, {i, down}, {i + size, down}, {i + size, j}})] = struct{}{}
					}
				}

				if i-size >= 0 {
					_, checkCorner1 := treeCoordinates[stringCoordinate(i-size, down)]
					_, checkCorner2 := treeCoordinates[stringCoordinate(i-size, j)]

					if checkCorner1 && checkCorner2 {
						foundSquares[squareKey([][]int{{i, j}, {i, down}, {i - size, down}, {i - size, j}})] = struct{}{}
					}
				}
			}
		}

		for up >= 0 {
			up--
			size := j - up
			_, ok := treeCoordinates[stringCoordinate(i, up)]
			if ok {
				if i+size < maxCoord {
					_, checkCorner1 := treeCoordinates[stringCoordinate(i+size, up)]
					_, checkCorner2 := treeCoordinates[stringCoordinate(i+size, j)]

					if checkCorner1 && checkCorner2 {
						foundSquares[squareKey([][]int{{i, j}, {i, up}, {i + size, up}, {i + size, j}})] = struct{}{}
					}
				}

				if i-size >= 0 {
					_, checkCorner1 := treeCoordinates[stringCoordinate(i-size, up)]
					_, checkCorner2 := treeCoordinates[stringCoordinate(i-size, j)]

					if checkCorner1 && checkCorner2 {
						foundSquares[squareKey([][]int{{i, j}, {i, up}, {i - size, up}, {i - size, j}})] = struct{}{}
					}
				}
			}
		}
	}

	return len(foundSquares), count, rotateCount
}
