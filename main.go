package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE     = 100_000_000
	CHUNKS   = 8
	MaxValue = 1_000_000_000
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)
	for i := range data {
		data[i] = rand.Intn(MaxValue) + 1 // more than zero
	}

	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	result := data[0]

	for _, num := range data {
		if result < num {
			result = num
		}
	}

	return result
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	var chunks int

	if len(data) < CHUNKS {
		chunks = len(data)
	} else {
		chunks = CHUNKS
	}

	maxValues := make([]int, chunks)
	chunkSize := len(data) / chunks

	var wg sync.WaitGroup

	for i := 0; i < chunks; i++ {
		firstElement := i * chunkSize
		lastElement := firstElement + chunkSize

		if i == chunks-1 {
			lastElement = len(data)
		}

		wg.Add(1)
		go func(chunk []int, idx int) {
			defer wg.Done()
			maxValues[idx] = maximum(chunk)
		}(data[firstElement:lastElement], i)
	}

	wg.Wait()

	result := maximum(maxValues)

	return result
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)
	if len(data) == 0 {
		fmt.Println("Пустой массив")
		return
	}

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	result := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", result, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	result = maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", result, elapsed)
}
