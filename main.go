package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates a slice of random positive integers
// of the given size. For a non-positive size it returns an empty slice.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)
	for i := range data {
		data[i] = rand.Intn(1_000_000) + 1
	}

	return data
}

// maximum returns the maximum value in the slice.
// For an empty slice it returns 0.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	max := data[0]
	for _, value := range data[1:] {
		if value > max {
			max = value
		}
	}

	return max
}

// maxChunks splits the slice into CHUNKS parts, finds the maximum in each part
// concurrently in a separate goroutine, and returns the maximum among them.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	if len(data) < CHUNKS {
		return maximum(data)
	}

	chunkSize := len(data) / CHUNKS
	maxima := make([]int, CHUNKS)

	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			// The last chunk includes the remainder of the slice
			// when its length is not divisible by CHUNKS.
			end = len(data)
		}

		go func(chunk []int, index int) {
			defer wg.Done()
			maxima[index] = maximum(chunk)
		}(data[start:end], i)
	}

	wg.Wait()

	return maximum(maxima)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	start := time.Now()
	data := generateRandomElements(SIZE)
	fmt.Printf("Генерация заняла: %d мкс\n", time.Since(start).Microseconds())

	fmt.Println("Ищем максимальное значение в один поток")
	start = time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", max, elapsed)
}
