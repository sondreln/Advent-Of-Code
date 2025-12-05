package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type Combo struct {
    Direction string
    Steps     int
}

func main() {
    filePath := "01/input.txt"

    file, err := os.Open(filePath)
    if err != nil {
        log.Fatalf("error opening file: %v", err)
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)

	currentOne := 50
    currentTwo := 50
    counterOne := 0
    counterTwo := 0
	
    for scanner.Scan() {
		line := scanner.Text()
		var zerosOne, zerosTwo int
        currentOne, zerosOne = partOne(line, currentOne)
        currentTwo, zerosTwo = partTwo(line, currentTwo)
        counterOne += zerosOne
        counterTwo += zerosTwo
    }

	fmt.Printf("Counter one: %d\nCounter two: %d\n", counterOne, counterTwo)}

/*
	The attached document (your puzzle input) contains a sequence of rotations,
	one per line, which tell you how to open the safe. A rotation starts with
	an L or R which indicates whether the rotation should be to the left
	(toward lower numbers) or to the right (toward higher numbers). Then, the
	rotation has a distance value which indicates how many clicks the dial
	should be rotated in that direction.

	So, if the dial were pointing at 11, a rotation of R8 would cause the dial
	to point at 19. After that, a rotation of L19 would cause it to point at 0.

	Because the dial is a circle, turning the dial left from 0 one click makes
	it point at 99. Similarly, turning the dial right from 99 one click makes
	it point at 0.

	So, if the dial were pointing at 5, a rotation of L10 would cause it to
	point at 95. After that, a rotation of R5 could cause it to point at 0.

	The dial starts by pointing at 50.

	You could follow the instructions, but your recent required official North
	Pole secret entrance security training seminar taught you that the safe is
	actually a decoy. The actual password is the number of times the dial is
	left pointing at 0 after any rotation in the sequence.
*/
func partOne(line string, current int) (int, int) {
	var combo Combo
	combo.Direction = string(line[0])

	_, err := fmt.Sscanf(line[1:], "%d", &combo.Steps)
	if err != nil {
		log.Fatal(err)
	}

	count := 0
	
	switch combo.Direction {
	case "R":
		current = (current + combo.Steps) % 100
	case "L":
		current = (current - combo.Steps) % 100
		if current < 0 {
			current += 100
		}
	default:
		log.Fatalf("direction %q, line %q", combo.Direction, line)
	}

	if current == 0 {
		count++
	}

	return current, count
}

/*
	As you're rolling the snowballs for your snowman, you find another security
	document that must have fallen into the snow:

	"Due to newer security protocols, please use password method 0x434C49434B
	until further notice."

	You remember from the training seminar that "method 0x434C49434B" means
	you're actually supposed to count the number of times any click causes the
	dial to point at 0, regardless of whether it happens during a rotation or
	at the end of one.
	[...]
	Be careful: if the dial were pointing at 50, a single rotation like R1000
	would cause the dial to point at 0 ten times before returning back to 50!
*/
func partTwo(line string, current int) (int, int) {
	var combo Combo
	combo.Direction = string(line[0])

	_, err := fmt.Sscanf(line[1:], "%d", &combo.Steps)
	if err != nil {
		log.Fatal(err)
	}

	count := 0
	
	switch combo.Direction {
	case "R":
		for i := 0; i < combo.Steps; i++ {
			current = (current + 1) % 100
			if current == 0 {
				count++
			}
		}
	case "L":
		for i := 0; i < combo.Steps; i++ {
			current = (current - 1 + 100) % 100
			if current == 0 {
				count++
			}
		}
	default:
		log.Fatalf("direction %q, line %q", combo.Direction, line)
	}
	return current, count
}