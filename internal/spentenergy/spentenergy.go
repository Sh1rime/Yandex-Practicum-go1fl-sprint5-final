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
	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight: %.2f", weight)
	}
	speed := MeanSpeed(steps, height, duration)
	if speed == 0 {
		return 0, fmt.Errorf("failed to calculate speed: check steps (%d), height (%.2f), and time (%v)", steps, height, duration)
	}
	return weight * speed * duration.Minutes() / minInH * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight: %.2f", weight)
	}
	speed := MeanSpeed(steps, height, duration)
	if speed <= 0 {
		return 0, fmt.Errorf("failed to calculate speed: check steps (%d), height (%.2f), and time (%v)", steps, height, duration)
	}
	return weight * speed * duration.Minutes() / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}
	if height <= 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	return height * stepLengthCoefficient * float64(steps) / mInKm
}
