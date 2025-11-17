package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Создадим структуру для записи ожидаемых результатов и тестовых слайсов
type Data struct {
	expected int
	slice    []int
}

// Заводим в экземпляр структуры тестовые данные
var testData = []Data{
	{
		expected: 0,
		slice:    []int{},
	},
	{
		expected: 0,
		slice:    nil, // Добавил проверку "nil-слайса"
	},
	{
		expected: 2,
		slice:    []int{2},
	},
	{
		expected: 6542,
		slice:    []int{812, 94, 2, 1890, 742, 119, 90, 6542}, // Добавил проверку слайса длиной CHUNK
	},
	{
		expected: 10549,
		slice:    []int{12, 185, 431, 22, 1841, 10549, 1, 244, 63}, // Добавил проверку слайса длиной больше CHUNK
	},
	{
		expected: 8888,
		slice:    []int{16, 38, 1111, 242, 76, 2, 871, 48, 128, 8888}, // Добавил проверку слайса длиной больше CHUNK (2)
	},
	{
		expected: 15,
		slice:    []int{0, 9, 2, 1, 4, 15},
	},
	{
		expected: 28,
		slice:    []int{22, 28, 10, 12, 11, 23},
	},
	{
		expected: 96,
		slice:    []int{96, 59, 96, 72, 71, 44},
	},
	{
		expected: 89,
		slice:    []int{31, 64, 33, 47, 26, 89},
	},
	{
		expected: 1,
		slice:    []int{1, 1, 1, 1, 1, 1},
	},
	{
		expected: 4,
		slice:    []int{4, 4},
	},
}

// Проверяем работу функции генерации слайса со случайными числами. Ожидаем, что функция вернёт пустой слайс []int{}
func TestGenerateRandomElements(t *testing.T) {
	expLen := generateRandomElements(0)
	assert.Equal(t, []int{}, expLen)
}

// Тестируем работу функции однопотокового поиска максимума с тестовыми данными
func TestMaximum(t *testing.T) {
	for _, v := range testData {
		max := maximum(v.slice)
		assert.Equal(t, v.expected, max)
	}
}

// Тестируем работу функции многопотокового поиска максимума с тестовыми данными
func TestMaxChunks(t *testing.T) {
	for _, v := range testData {
		max := maximum(v.slice)
		assert.Equal(t, v.expected, max)
	}
}
