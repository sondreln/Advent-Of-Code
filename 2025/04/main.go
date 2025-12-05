package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	filePath := "04/input.txt"

	file, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var grid [][]rune
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		grid = append(grid, []rune(line))
	}

	counterOne := partOne(grid)
	counterTwo := partTwo(grid)
	fmt.Printf("Counter one: %d\nCounter two: %d\n", counterOne, counterTwo)
}

/*
	The rolls of paper (@) are arranged on a large grid; the Elves even have a
	helpful diagram (your puzzle input) indicating where everything is located.

	For example:

	..@@.@@@@.
	@@@.@.@.@@
	@@@@@.@.@@
	@.@@@@..@.
	@@.@@@@.@@
	.@@@@@@@.@
	.@.@.@.@@@
	@.@@@.@@@@
	.@@@@@@@@.
	@.@.@@@.@.

	The forklifts can only access a roll of paper if there are fewer than four
	rolls of paper in the eight adjacent positions. If you can figure out which
	rolls of paper the forklifts can access, they'll spend less time looking
	and more time breaking down the wall to the cafeteria.
*/
func partOne(grid [][]rune) int {
	rows := len(grid)
	cols := len(grid[0])
	count := 0

	directions := [8][2]int {
		{-1, -1}, {-1, 0}, {-1, 1},
		{0, -1}, /*self*/ {0, 1},
		{1, -1}, {1, 0}, {1, 1},
	}

	for r := range rows {
		for c := range cols {
			if grid[r][c] != '@' {
				continue
			}
			adjacent := 0
			for _, d := range directions {
				nr, nc := r + d[0], c + d[1]
				if nr < 0 || nr >= rows || nc < 0 || nc >= cols {
					continue
				}
				if grid[nr][nc] == '@' {
					adjacent++
				}
			}
			if adjacent < 4 {
				count++
			}
		}
	}
	return count
}

/*
	Now, the Elves just need help accessing as much of the paper as they can.

	Once a roll of paper can be accessed by a forklift, it can be removed. Once
	a roll of paper is removed, the forklifts might be able to access more
	rolls of paper, which they might also be able to remove. How many total
	rolls of paper could the Elves remove if they keep repeating this process?
*/
func partTwo(grid [][]rune) int {
	rows := len(grid)
	cols := len(grid[0])
	count := 0

	directions := [8][2]int {
		{-1, -1}, {-1, 0}, {-1, 1},
		{0, -1}, /*self*/ {0, 1},
		{1, -1}, {1, 0}, {1, 1},
	}
	step := func() int {
		changes := 0
		for r := range rows {
			for c := range cols {
				if grid[r][c] != '@' {
					continue
				}
				adjacent := 0
				for _, d := range directions {
					nr, nc := r + d[0], c + d[1]
					if nr < 0 || nr >= rows || nc < 0 || nc >= cols {
						continue
					}
					if grid[nr][nc] == '@' {
						adjacent++
					}
				}
				if adjacent < 4 {
					grid[r][c] = 'x'
					changes++
				}
			}
		}
		return changes
	}

	for {
		changes := step()
		if changes == 0 {
			break
		}
		count += changes
	}

	return count
}