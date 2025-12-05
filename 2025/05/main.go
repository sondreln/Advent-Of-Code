package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type interval struct {
	start int64
	end   int64
}

func main() {
	filePath := "05/input.txt"

	file, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)

	ranges := make([]interval, 0)
	ingredients := make([]int64, 0)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		if strings.Contains(line, "-") {
			parts := strings.SplitN(line, "-", 2)

			start, err := strconv.ParseInt(parts[0], 10, 64)
			if err != nil {
				log.Fatal(err)
			}

			end, err := strconv.ParseInt(parts[1], 10, 64)
			if err != nil {
				log.Fatal(err)
			}
			ranges = append(ranges, interval{start: start, end: end})
			continue
		}

		value, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			log.Fatal(err)
		}
		ingredients = append(ingredients, value)
	}

	counterOne := partOne(ingredients, ranges)
	counterTwo := partTwo(ranges)
	fmt.Printf("Counter one: %d\nCounter two: %d\n", counterOne, counterTwo)
}

/*
	The Elves in the kitchen explain the situation: because of their
	complicated new inventory management system, they can't figure out which of
	their ingredients are fresh and which are spoiled. When you ask how it
	works, they give you a copy of their database (your puzzle input).

	The database operates on ingredient IDs. It consists of a list of fresh
	ingredient ID ranges, a blank line, and a list of available ingredient IDs.
	[...]
	The fresh ID ranges are inclusive: the range 3-5 means that ingredient IDs
	3, 4, and 5 are all fresh. The ranges can also overlap; an ingredient ID is
	fresh if it is in any range.
*/
func partOne(ingredients []int64, ranges []interval) int {
	counter := 0
	for _, ingredient := range ingredients {
		found := false
		for _, r := range ranges {
			if ingredient >= r.start && ingredient <= r.end {
				found = true
				break
			}
		}

		if found {
			counter++
			continue
		}
	}

	return counter
}

/*
	So that they can stop bugging you when they get new inventory, the Elves
	would like to know all of the IDs that the fresh ingredient ID ranges
	consider to be fresh. An ingredient ID is still considered fresh if it is
	in any range.

	Now, the second section of the database (the available ingredient IDs) is
	irrelevant. Here are the fresh ingredient ID ranges from the above example:

	3-5
	10-14
	16-20
	12-18

	The ingredient IDs that these ranges consider to be fresh are
	3, 4, 5, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, and 20.
	So, in this example, the fresh ingredient ID ranges consider a
	total of 14 ingredient IDs to be fresh.
*/
func partTwo(ranges []interval) int64 {
	s := slices.Clone(ranges)
	slices.SortFunc(s, func(a, b interval) int {
		switch {
		case a.start < b.start:
			return -1
		case a.start > b.start:
			return 1
		default:
			if a.end < b.end {
				return -1
			}
			if a.end > b.end {
				return 1
			}
			return 0
		}
	})

	merged := make([]interval, 0, len(s))
	current := s[0]

	for _, r := range s[1:] {
		if r.start <= current.end + 1 { 
			if r.end > current.end {
				current.end = r.end
			}
			continue
		}
		merged = append(merged, current)
		current = r
	}
	merged = append(merged, current)

	var total int64
	for _, m := range merged {
		total += (m.end - m.start + 1)
	}

	return total
}
