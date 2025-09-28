package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	size := 100
	result := generateRandomElements(size)
	if result == nil {
		t.Fatalf("function returns nil for size: %d", size)
	}
	//проверяем на ошибку
	if len(result) != size {
		t.Errorf("expected lenght: %d, got: %d", size, len(result))
	}
	//проверяем на нулевой размер
	resultZero := generateRandomElements(0)
	if resultZero != nil {
		t.Errorf("expected nil for size 0, got: %v", resultZero)
	}
	//проверка на отрицательное число
	resultNegative := generateRandomElements(-10)
	if resultNegative != nil {
		t.Errorf("expected nil for negative sixe, got: %v", resultNegative)
	}
}

func TestMaximum(t *testing.T) {
	//пустой слайс
	dataZero := []int{}
	expectedZero := 0
	resultZero := maximum(dataZero)
	if resultZero != expectedZero {
		t.Errorf("expected: %d, got: %d", expectedZero, resultZero)
	}
	//1 положительный элемент
	dataUnit := []int{5}
	expectedUnit := 5
	resultUnit := maximum(dataUnit)
	if resultUnit != expectedUnit {
		t.Errorf("expected: %d, got: %d", expectedUnit, resultUnit)
	}
	//1 отрицательноый элемент
	dataNegative := []int{-5}
	expectedNegative := -5
	resultNegative := maximum(dataNegative)
	if resultNegative != expectedNegative {
		t.Errorf("expected: %d, got: %d", expectedNegative, resultNegative)
	}
	//несколько положительных элементов
	dataPositive := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	expectedPositive := 10
	resultPositive := maximum(dataPositive)
	if resultPositive != expectedPositive {
		t.Errorf("expected: %d, got: %d", expectedPositive, resultPositive)
	}

	//смешанные числа
	dataMixed := []int{1, -2, -3, 4, -5, 6, 7, 8, -9, 10}
	expectedMixed := 10
	resultMixed := maximum(dataMixed)
	if resultMixed != expectedMixed {
		t.Errorf("expected: %d, got: %d", expectedMixed, resultMixed)
	}
}
