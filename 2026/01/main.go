package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"strconv"
)

func max(counts map[int]int) (int, int) {
	var maxKey int
	var maxValue int
	first := true

	for k, v := range counts {
		if first || v > maxValue {
			maxKey = k
			maxValue = v
			first = false
		}
	}

	return maxKey, maxValue
}

func min(counts map[int]int) (int, int) {
	var minKey int
	var minValue int
	first := true

	for k, v := range counts {
		if first || v < minValue {
			minKey = k
			minValue = v
			first = false
		}
	}

	return minKey, minValue
}

func main() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}

	filePath := os.Args[1]
	file, err := os.Open(filePath)
	if err != nil {
		os.Exit(1)
	}
	defer file.Close()

	counts := make(map[int]int)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			os.Exit(1)
		}
		counts[id]++
	}
	if err := scanner.Err(); err != nil {
		os.Exit(1)
	}

	countsCopy := maps.Clone(counts)

	var productMaxes = 1
	for range 3 {
		k, v := max(counts)
		fmt.Println(k, v)
		productMaxes *= k
		delete(counts, k)
	}

	fmt.Println(productMaxes)

	var productMins = 1
	for range 3 {
		k, v := min(countsCopy)
		fmt.Println(k, v)
		productMins *= k
		delete(countsCopy, k)
	}

	fmt.Println(productMins)
}
