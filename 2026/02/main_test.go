package main

import "testing"

func TestTotalDistance(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}
	for _, test := range tests {
		t.Run(test.program, func(t *testing.T) {
			got := totalDistance(test.program)
			if got != test.want {
				t.Errorf("totalDistance(%q) = %d, want %d", test.program, got, test.want)
			}
		})
	}
}
