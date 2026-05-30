package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("ошибка: количество шагов должно быть положительным")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("ошибка: вес должен быть положительным")
	}
	if height <= 0 {
		return 0, fmt.Errorf("ошибка: рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("ошибка: время должно быть положительным")
	}
	mSpeed := MeanSpeed(steps, height, duration)
	durationInMin := duration.Minutes()
	calories := (weight * mSpeed * durationInMin) / minInH
	runCalories := calories * walkingCaloriesCoefficient
	return runCalories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("ошибка: количество шагов должно быть положительным")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("ошибка: вес должен быть положительным")
	}
	if height <= 0 {
		return 0, fmt.Errorf("ошибка: рост должен быть положительным")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("ошибка: время должно быть положительным")
	}
	mSpeed := MeanSpeed(steps, height, duration)
	durationInMin := duration.Minutes()
	calories := (weight * mSpeed * durationInMin) / minInH
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps < 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}
	dist := Distance(steps, height)
	avgSpeed := dist / duration.Hours()
	return avgSpeed
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	sLength := height * stepLengthCoefficient
	totalSteps := float64(steps) * sLength
	distance := totalSteps / mInKm
	return distance
}
