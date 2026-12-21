package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Printf("error on opening file %v\n", err)
	}

	scanner := bufio.NewScanner(file)
	ids := []int{}
	for scanner.Scan() {
		id := scanner.Text()
		intId, err := strconv.Atoi(id)
		if err != nil {
			fmt.Printf("error converting integer %v\n", err)
		}
		ids = append(ids, intId)
	}

	frequencyIds, err := nFrequentNumbers(ids, 3)
	if err != nil {
		fmt.Printf("error getting frequency %v\n", err)
	}

	fmt.Println(frequencyIds)

	product := 1
	for _, id := range frequencyIds {
		product = product * id
	}

	fmt.Printf("product: %d\n", product)
}

type nFrequentNode struct {
	id        int
	frequency int
}

func nFrequentNumbers(nums []int, n int) ([]int, error) {
	if n <= 0 {
		return []int{}, errors.New("n must be positive")
	}

	frequencyMap := map[int]int{}
	for _, num := range nums {
		frequencyMap[num] = frequencyMap[num] + 1
	}

	highestFrequency := []nFrequentNode{}
	for num, frequency := range frequencyMap {
		if len(highestFrequency) == 0 {
			highestFrequency = append(highestFrequency, nFrequentNode{id: num, frequency: frequency})
		}

		for i, highest := range highestFrequency {
			fmt.Println(frequency)
			if frequency > highest.frequency {
				highestFrequency = append(highestFrequency[:i], append([]nFrequentNode{{id: num, frequency: frequency}}, highestFrequency[i:]...)...)
				break
			}
		}
		if len(highestFrequency) > n {
			highestFrequency = highestFrequency[:n]
		}
	}

	nFrequent := []int{}
	for _, highest := range highestFrequency {
		nFrequent = append(nFrequent, highest.id)
	}

	return nFrequent, nil
}
