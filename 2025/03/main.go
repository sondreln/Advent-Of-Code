package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	filePath := "03/input.txt"

	file, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	// exsample_data := []string{
	// 	"987654321111111",
	// 	"811111111111119",
	// 	"234234234234278",
	// 	"818181911112111",
	// }

	counterOne := 0
	counterTwo := 0

	for scanner.Scan() {
		line := scanner.Text()
		digits := strings.Split(line, "")

		bank := make([]int, len(digits))

		for i, d := range digits {
			bank[i], _ = strconv.Atoi(d)
		}
		counterOne += partOne(bank)
		counterTwo += partTwo(bank)
	}
	fmt.Printf("Counter one: %d\nCounter two: %d\n", counterOne, counterTwo)
}


/*
The batteries are arranged into banks; each line of digits in your input
corresponds to a single bank of batteries. Within each bank, you need to
turn on exactly two batteries; the joltage that the bank produces is equal
to the number formed by the digits on the batteries you've turned on. For
example, if you have a bank like 12345 and you turn on batteries 2 and 4,
the bank would produce 24 jolts. (You cannot rearrange batteries.)
*/
func partOne(bank []int) int {
	best := -1

	for i := range bank {
		for j := i+1; j < len(bank); j++ {
			value := 10*bank[i] + bank[j]
			if value > best {
				best = value
			}
		}
	}

	return best
}

/*
Now, you need to make the largest joltage by turning on exactly twelve
batteries within each bank.

The joltage output for the bank is still the number formed by the digits of
the batteries you've turned on; the only difference is that now there will
be 12 digits in each bank's joltage output instead of two.
*/
func partTwo(bank []int) int {
	// Antall gyldige batterier
	const k = 12

	// Greedy ... ?
	result := make([]int, k)
	start := 0

	for i := range k {
		// Må gi rom for dei resterande verdiane
		remaining := k - i - 1
		// Må ha kontroll på siste index eg kan velje frå
		maxIndex := len(bank) - remaining - 1

		best := -1
		bestIndex := start

		for i := start; i <= maxIndex; i++ {
			if bank[i] > best {
				best = bank[i]
				bestIndex = i
			}
		}

		result[i] = best
		start = bestIndex + 1
	}

	// Må konvertere dei 12 tala tilbake til eit heiltal som kan returnerast
	value := 0
	for _, d := range result {
		value = value*10 + d
	}

	return value
}
