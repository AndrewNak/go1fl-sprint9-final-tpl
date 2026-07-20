package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{"пустой слайс", 0, 0},
		{"отрицательный размер", -5, 0},
		{"положительный размер", 10, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.want {
				t.Errorf("generateRandomElements(%d) длина = %d, ожидалось %d", tt.size, len(got), tt.want)
			}
			if tt.size > 0 && got == nil {
				t.Error("generateRandomElements вернул nil для положительного размера")
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"пустой слайс", []int{}, 0},
		{"один элемент", []int{42}, 42},
		{"два элемента", []int{1, 2}, 2},
		{"несколько элементов", []int{100, 200, 150}, 200},
		{"одинаковые элементы", []int{5, 5, 5}, 5},
		{"большой максимум в конце", []int{1, 2, 3, 4, 5}, 5},
		{"большой максимум в середине", []int{1, 5, 2, 3, 4}, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("maximum(%v) = %d, ожидалось %d", tt.data, got, tt.want)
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
		{"пустой слайс", []int{}, 0},
		{"один элемент", []int{42}, 42},
		{"меньше чем CHUNKS элементов", []int{1, 2, 3, 4, 5}, 5},
		{"ровно CHUNKS элементов", []int{10, 20, 30, 40, 50, 60, 70, 80}, 80},
		{"больше чем CHUNKS элементов", []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}, 100},
		{"неотсортированный", []int{5, 1, 9, 3, 7, 2, 8, 4, 6}, 9},
		{"все элементы равны", []int{7, 7, 7, 7, 7, 7, 7, 7, 7}, 7},
		// Добавим тест с 2 элементами (меньше CHUNKS)
		{"два элемента", []int{10, 20}, 20},
		// Добавим тест с 3 элементами
		{"три элемента", []int{5, 15, 10}, 15},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			if got != tt.want {
				t.Errorf("maxChunks(%v) = %d, ожидалось %d", tt.data, got, tt.want)
			}
		})
	}
}
