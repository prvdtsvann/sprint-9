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

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	result := make([]int, size)

	for i := 0; i < size; i++ {
		result[i] = r.Int()
	}
	return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}
	maxVal := data[0]
	for _, num := range data {
		if num > maxVal {
			maxVal = num
		}
	}
	return maxVal
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	dataLen := len(data)
	if dataLen == 0 {
		fmt.Println("slice is empty")
		return 0
	}

	maxValues := make([]int, CHUNKS)
	chunkSize := dataLen / CHUNKS

	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		startIndex := i * chunkSize
		finalIndex := startIndex + chunkSize
		if i == CHUNKS-1 {
			finalIndex = dataLen
		}

		go func() {
			defer wg.Done()
			part := data[startIndex:finalIndex]
			maxValues[i] = maximum(part)
		}()
	}
	wg.Wait()

	maxOfMax := maximum(maxValues)

	return maxOfMax
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	data := generateRandomElements(SIZE)
	if data == nil {
		fmt.Println("failes to generate data")
		return
	}

	fmt.Println("Ищем максимальное значение в один поток")

	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)

	start = time.Now()
	max1 := maxChunks(data)
	elapsed1 := time.Since(start)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max1, elapsed1.Microseconds())
}
