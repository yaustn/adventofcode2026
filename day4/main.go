package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
	}

	fileScanner := bufio.NewScanner(file)
	instructions := []string{}
	for fileScanner.Scan() {
		text := fileScanner.Text()
		instructions = append(instructions, text)
	}
	if fileScanner.Err() != nil {
		fmt.Println(fileScanner.Err())
	}

	fmt.Println(countInstructions(instructions))
	fmt.Println(countInstructions([]string{strings.Join(instructions, "")}))
	//fmt.Println(findMinInstruction("??bgo?"))
}

func countInstructions(instructions []string) int {
	count := 0
	for _, instruction := range instructions {
		minInstruction := findMinInstruction(instruction)
		count += len(minInstruction)
	}

	return count
}

func findMinInstruction(instructions string) string {
	for i := range len(instructions) - 1 {
		check := instructions[:i+1]
		fits := len(instructions) / len(check)

		match := true
		for j := range fits {
			var check2 string
			if (j+1)*len(check)+i+1 >= len(instructions) {
				check2 = instructions[j*len(check)+i+1:]
			} else {
				check2 = instructions[j*len(check)+i+1 : (j+1)*len(check)+i+1]
			}

			matches, matchesAs := matches(check, check2)
			if !matches {
				match = false
				break
			}
			check = matchesAs
		}
		if match {
			return check
		}
	}

	return instructions
}

// alternative solution:
// instead of matching chunks, you can use offsets and think of each chunk as a row
// each column of those rows must match each other, skipping question marks.
func matches(color1, color2 string) (bool, string) {
	if len(color2) > len(color1) {
		return false, color1
	}

	matchesAsBuilder := strings.Builder{}
	for i := range len(color1) {
		if i > len(color2)-1 {
			return true, color1
		}

		if color1[i] == '?' {
			matchesAsBuilder.WriteRune(rune(color2[i]))
			continue
		} else {
			matchesAsBuilder.WriteRune(rune(color1[i]))
		}

		if color2[i] == '?' {
			continue
		}

		if color1[i] != color2[i] {
			return false, color1
		}
	}

	return true, matchesAsBuilder.String()
}
