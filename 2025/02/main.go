package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type IDRange struct {
	Start int
	End   int
}

func main() {
	filePath := "02/input.txt"

	file, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			log.Fatal(err)
		}
		log.Fatal("file is empty")
    }
	line := scanner.Text()
	rangeStrings := strings.Split(line, ",")

	var ranges []IDRange
	for _, s := range rangeStrings {
		parts := strings.SplitN(s, "-", 2)

		start, err := strconv.Atoi(parts[0])
		if err != nil {
			log.Fatal(err)
		}
		end, err := strconv.Atoi(parts[1])
		if err != nil {
			log.Fatal(err)
		}
		ranges = append(ranges, IDRange{Start: start, End: end})
	}

	counterOne := 0
	counterTwo := 0
	for _, r := range ranges {
		for id := r.Start; id <= r.End; id++ {
			if partOne(id) {
				counterOne += id
			}
			if partTwo(id) {
				counterTwo += id
			}
		}
	}

	fmt.Printf("Counter one: %d\nCounter two: %d\n", counterOne, counterTwo)
}

/*
Sjekker for om tallet består av to like halvdeler. 
For eksempel:
- 1212 (12 og 12)
- 123123 (123 og 123)
- 9999 (99 og 99)
*/
func partOne(id int) bool {
    s := strconv.Itoa(id)
    n := len(s)

    if n%2 != 0 {
        return false
    }

    half := n / 2
    return s[:half] == s[half:]
}

/*
Sjekker for om tallet har et mønster som gjentas to eller flere ganger. 
For eksempel:
- 1212 (12 gjentas)
- 123123 (123 gjentas)
- 9999 (9 gjentas)
*/
func partTwo(id int) bool {
    s := strconv.Itoa(id)
	n := len(s)

	for size := 1; size <= n/2; size++ {
		if n%size != 0 {
			continue
		}

		repeatCount := n / size
		if repeatCount < 2 {
			continue
		}

		pattern := s[:size]
		ok := true
		
		for i := size; i < n; i += size {
			if s[i:i+size] != pattern {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}

   	return false
}