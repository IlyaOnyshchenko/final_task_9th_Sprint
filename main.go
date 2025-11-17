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

// Функция generateRandomElements по заданному размеру слайса создает слайс с случайными числами
func generateRandomElements(size int) []int {
	// При нулевом размере слайса возвращаем пустой слайс
	if size == 0 {
		return []int{}
	}
	// По заданному размеру создаём слайс нужной длины и ёмкости
	randomSlice := make([]int, size)
	// Используем локальный источник для генерации чисел и заполняем ими слайс
	rand := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < len(randomSlice); i++ {
		// Генерируем случайное число
		src := rand.Intn(100000000)
		randomSlice[i] = int(src)
	}
	// Возвращаем из функции готовый слайс
	return randomSlice
}

// Функция maximum возвращает максимальный элемент в переданном слайсе
func maximum(data []int) int {
	// При нулевой длине слайса возвращаем 0
	if len(data) == 0 {
		return 0
	}
	// Если слайс содержит один элемент, то возвращаем первый элемент
	globalMax := data[0]
	// Если длина слайса больше 1, то ищем максимум
	if len(data) > 1 {
		// Ищем максимум
		for _, val := range data {
			if val >= globalMax {
				globalMax = val
			}
		}
	}
	// Возвращаем максимум
	return globalMax
}

// Функция maxChunks реализует потоковый поиск максимального элемента в слайсе
func maxChunks(data []int) int {
	// При нулевой длине слайса возвращаем 0
	if len(data) == 0 {
		return 0
	}
	// Если слайс содержит один элемент, то возвращаем первый элемент
	globalMax := data[0]
	// Если длина слайса больше 1, то ищем максимум
	if len(data) > 1 {
		// Синхронизацию горутин осуществляем локально в функции
		var wg sync.WaitGroup
		// Создаём слайс для максимумов
		chunkMaxes := make([]int, CHUNKS)
		// Для избежания гонки и синхронизации горутин создаём канал, куда будем добавлять результаты работы горутин
		results := make(chan int, CHUNKS)
		// Создаём цикл для вызова горутин
		for j := 0; j < CHUNKS; j++ {
			wg.Add(1)
			go func(chunkIndex int) {
				defer wg.Done()
				// Задаём начальный и конечный индексы
				start := chunkIndex * (len(data) / CHUNKS)
				end := start + (len(data) / CHUNKS)
				// Для последней части конец среза может выйти за границы массива
				if chunkIndex == CHUNKS-1 {
					end = len(data)
				}
				chunkMax := maximum(data[start:end])
				results <- chunkMax
			}(j)
		}
		wg.Wait()
		// Закрываем канал после цикла
		close(results)
		// Из канала достаём значения максимумов на отрезках и добавляем в срез максимумов
		for i := 0; i < CHUNKS; i++ {
			chunkMaxes[i] = <-results
		}
		// Ищем максимум среди максимальных значений отрезков
		globalMax = maximum(chunkMaxes)
	}
	// Возвращаем значение максимума
	return globalMax
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// Создаём слайс со случайными числами размером SIZE
	randomSlice := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// Ищем в один поток максимум, находим время выполнения по разнице перед вызовом функции max и временем после её выполнения
	start := time.Now()
	max := maximum(randomSlice)
	elapsed := time.Since(start).Microseconds()
	// Результат выводим в микросекундах
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d mks\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// Ищем в несколько потоков максимум, находим время выполнения по разнице перед вызовом функции max и временем после её выполнения
	start = time.Now()
	max = maxChunks(randomSlice)
	elapsed = time.Since(start).Microseconds()
	// Результат выводим в микросекундах
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d mks\n", max, elapsed)
}
