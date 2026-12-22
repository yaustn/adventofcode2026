package main

import (
	"fmt"
	"os"
	"strings"
)

var waypoints = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	instructions := strings.TrimSpace(string(input))
	fmt.Println(distance(rearrange(instructions)))
	/*
		instructions1 := "roygbv"
		instructions2 := "vbgyor"
		instructions3 := "vvvvvv"

		fmt.Println(distance(instructions1))
		fmt.Println(distance(instructions2))
		fmt.Println(distance(instructions3))
	*/

	test1 := "vrvbvg"
	fmt.Println(distance(rearrange(test1)))

	test2 := "groovyyoyo"
	fmt.Println(distance(rearrange(test2)))

	test3 := "roygbvroygbvroygbv"
	fmt.Println(distance(rearrange(test3)))
}

func rearrange(instructions string) string {
	counts := map[rune]int{}
	for _, instruction := range instructions {
		counts[instruction]++
	}

	sb := strings.Builder{}
	for _, char := range []rune{'r', 'v', 'b', 'g', 'y', 'o'} {
		for range counts[char] {
			sb.WriteRune(char)
		}
	}

	return sb.String()
}

func distance(instructions string) int {
	distance := 0
	current := 0
	for _, instruction := range instructions {
		travel := (((waypoints[instruction] - current) + 5) % 6) + 1
		current = waypoints[instruction]
		distance += travel
	}

	return distance
}
