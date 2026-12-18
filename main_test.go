package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{name: "обычный размер", size: 100, want: 100},
		{name: "размер 1", size: 1, want: 1},
		{name: "размер 0", size: 0, want: 0},
		{name: "отрицательный размер", size: -10, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			assert.Len(t, got, tt.want)

			for _, v := range got {
				assert.Positive(t, v, "все сгенерированные числа должны быть положительными")
			}
		})
	}

	t.Run("данные случайны", func(t *testing.T) {
		first := generateRandomElements(1000)
		second := generateRandomElements(1000)
		assert.NotEqual(t, first, second)
	})
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "пустой слайс", data: []int{}, want: 0},
		{name: "nil слайс", data: nil, want: 0},
		{name: "один элемент", data: []int{42}, want: 42},
		{name: "максимум в конце", data: []int{1, 2, 3, 4, 5}, want: 5},
		{name: "максимум в начале", data: []int{5, 4, 3, 2, 1}, want: 5},
		{name: "максимум в середине", data: []int{1, 7, 3, 2}, want: 7},
		{name: "все одинаковые", data: []int{9, 9, 9}, want: 9},
		{name: "отрицательные числа", data: []int{-5, -1, -10}, want: -1},
		{name: "большие значения", data: []int{1_000_000, 999_999, 500_000}, want: 1_000_000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, maximum(tt.data))
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "пустой слайс", data: []int{}, want: 0},
		{name: "nil слайс", data: nil, want: 0},
		{name: "один элемент", data: []int{7}, want: 7},
		{name: "меньше CHUNKS элементов", data: []int{1, 2, 3}, want: 3},
		{name: "ровно CHUNKS элементов", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
		{name: "максимум в последнем чанке", data: []int{1, 2, 3, 4, 5, 6, 7, 100}, want: 100},
		{name: "не делится на CHUNKS", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1000}, want: 1000},
		{name: "большой слайс", data: generateRandomElements(100_000)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			want := maximum(tt.data)
			assert.Equal(t, want, got)
		})
	}

	t.Run("результат совпадает с maximum", func(t *testing.T) {
		data := generateRandomElements(10_000)
		assert.Equal(t, maximum(data), maxChunks(data))
	})
}
