package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	t.Run("обычный размер", func(t *testing.T) {
		data := generateRandomElements(100)
		if len(data) != 100 {
			t.Errorf("ожидали длину 100, получили %d", len(data))
		}
	})
	t.Run("размер 0", func(t *testing.T) {
		data := generateRandomElements(0)
		if len(data) != 0 {
			t.Errorf("ожидали пустой слайс, получили длину %d", len(data))
		}
	})
	t.Run("отрицательный размер", func(t *testing.T) {
		data := generateRandomElements(-5)
		if len(data) != 0 {
			t.Errorf("ожидали пустой слайс, получили длину %d", len(data))
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("обычный слайс", func(t *testing.T) {
		result := maximum([]int{3, 1, 4, 1, 5, 9, 2, 6})
		if result != 9 {
			t.Errorf("ожидали 9, получили %d", result)
		}
	})
	t.Run("один элемент", func(t *testing.T) {
		result := maximum([]int{42})
		if result != 42 {
			t.Errorf("ожидали 42, получили %d", result)
		}
	})
	t.Run("пустой слайс", func(t *testing.T) {
		result := maximum([]int{})
		if result != 0 {
			t.Errorf("ожидали 0, получили %d", result)
		}
	})
}