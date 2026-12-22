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
	instructions := strings.Trim(string(input), " \n")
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
		counts[instruction] = counts[instruction] + 1
	}

	sb := strings.Builder{}
	for _, rune := range []rune{'r', 'v', 'b', 'g', 'y', 'o'} {
		for range counts[rune] {
			sb.WriteRune(rune)
		}
	}

	return sb.String()
}

func distance(instructions string) int {
	distance := 0
	current := 0
	for _, instruction := range instructions {
		travel := (len(waypoints) + waypoints[instruction] - current) % 6
		if travel == 0 {
			travel = 6
		}

		current = current + travel
		if current >= 6 {
			current = current % 6
		}

		distance = distance + travel
	}

	return distance
}
