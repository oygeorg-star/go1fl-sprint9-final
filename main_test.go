package main

import (
	"math/rand"
	"slices"
	"strconv"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	for _, size := range []int{-10, -1, 0, 1, 5, 1000} {
		t.Run(fmtSize(size), func(t *testing.T) {
			data := generateRandomElements(size)
			want := size
			if want < 0 {
				want = 0
			}
			if len(data) != want {
				t.Fatalf("generateRandomElements(%d) length = %d, want %d", size, len(data), want)
			}
			for i, value := range data {
				if value <= 0 {
					t.Fatalf("element %d is not positive: %d", i, value)
				}
			}
		})
	}
}

func fmtSize(size int) string {
	return "size=" + strconv.Itoa(size)
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"one", []int{42}, 42},
		{"ascending", []int{1, 2, 3, 4, 5}, 5},
		{"descending", []int{9, 7, 5, 3}, 9},
		{"middle", []int{1, 200, 3, 2}, 200},
		{"equal", []int{5, 5, 5}, 5},
		{"negative", []int{-9, -12, -4}, -4},
		{"mixed", []int{-4, 0, 9, -1}, 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"one", []int{42}, 42},
		{"less than eight", []int{1, 4, 2}, 4},
		{"exactly eight", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"not divisible", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 100, 2}, 100},
		{"first chunk", []int{100, 2, 3, 4, 5, 6, 7, 8, 9}, 100},
		{"last chunk", []int{1, 2, 3, 4, 5, 6, 7, 8, 999}, 999},
		{"negative", []int{-10, -2, -3, -4, -5, -6, -7, -8, -9}, -2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := slices.Clone(tt.data)
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
			}
			if !slices.Equal(before, tt.data) {
				t.Error("maxChunks changed its input")
			}
		})
	}
}

func TestMaxChunksMatchesMaximum(t *testing.T) {
	random := rand.New(rand.NewSource(42))
	for size := 0; size <= 1003; size++ {
		data := make([]int, size)
		for i := range data {
			data[i] = random.Intn(2001) - 1000
		}
		if got, want := maxChunks(data), maximum(data); got != want {
			t.Fatalf("size %d: maxChunks = %d, maximum = %d", size, got, want)
		}
	}
}
