package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000 // 100 миллионов
	CHUNKS = 8
)

// generateRandomElements генерирует слайс случайных целых положительных чисел заданного размера.
// Если size == 0, возвращает пустой слайс.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	data := make([]int, size)
	// Используем отдельный источник для разнообразия
	src := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < size; i++ {
		data[i] = src.Int() // неотрицательное целое
	}
	return data
}

// maximum возвращает максимальное значение в слайсе.
// Для пустого слайса возвращает 0.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for _, v := range data[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

// maxChunks разбивает слайс на CHUNKS частей, параллельно находит максимум в каждой части,
// затем возвращает глобальный максимум.
// Если слайс пуст, возвращает 0.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkSize := len(data) / CHUNKS
	if chunkSize == 0 {
		// Если элементов меньше, чем CHUNKS, обрабатываем все в одной горутине
		chunkSize = len(data)
	}

	maxValues := make([]int, CHUNKS)
	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			end = len(data) // последний кусок захватывает остаток
		}
		// Если start >= len(data), то этот кусок пуст – пропускаем
		if start >= len(data) {
			wg.Done()
			continue
		}
		// Захватываем индексы для горутины
		go func(idx int, slice []int) {
			defer wg.Done()
			maxValues[idx] = maximum(slice)
		}(i, data[start:end])
	}

	wg.Wait()

	// Находим максимум среди частичных максимумов
	globalMax := 0
	for _, v := range maxValues {
		if v > globalMax {
			globalMax = v
		}
	}
	return globalMax
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max1 := maximum(data)
	elapsed1 := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d μs\n", max1, elapsed1)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max2 := maxChunks(data)
	elapsed2 := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d μs\n", max2, elapsed2)
}