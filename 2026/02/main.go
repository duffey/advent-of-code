package main

import (
	"fmt"
	"os"
)

func distance(from rune, to rune) int {
	wp := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	var d int
	if from == to {
		return 6
	} else if wp[from] < wp[to] {
		d = wp[to] - wp[from]
	} else { // wp[to] > wp[from]
		d = 6 + wp[to] - wp[from]
	}
	//fmt.Printf("%c -> %c: %d\n", from, to, d)
	return d
}

func totalDistance(program string) int {
	from := 'r'
	d := 0
	for _, to := range program {
		d += distance(from, to)
		from = to
	}
	return d
}

func main() {
	content, err := os.ReadFile("input.txt")
	if err != nil {
		os.Exit(1)
	}
	program := string(content)
	// Remove the newline at the end of the file
	program = program[:len(program)-1]
	fmt.Println(totalDistance(program))

	counts := make(map[rune]int)
	for _, wp := range program {
		counts[wp]++
	}
	from := 'r'
	td := 0
	for len(counts) > 0 {
		var max int
		var maxK rune
		first := true
		for to := range counts {
			d := distance(from, to)
			if first || d > max {
				max = d
				maxK = to
				first = false
			}
		}
		td += max
		counts[maxK]--
		if counts[maxK] == 0 {
			delete(counts, maxK)
		}
		from = maxK
	}
	fmt.Println(td)
}
