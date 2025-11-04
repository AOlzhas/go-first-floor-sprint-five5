package spentenergy

import (
	"errors"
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
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("invalid parameters")
	}
	mean := MeanSpeed(steps, height, duration)
	mins := duration.Minutes()
	cals := (weight * mean * mins) / float64(minInH)
	return cals * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("invalid parameters")
	}
	mean := MeanSpeed(steps, height, duration)
	mins := duration.Minutes()
	cals := (weight * mean * mins) / float64(minInH)
	return cals, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	// TODO из ТЗ: добавить проверки отрицательных шагов (должно возвращать 0)
	if duration <= 0 || steps < 0 || height <= 0 {
		return 0
	}
	dist := Distance(steps, height) // км
	h := duration.Hours()
	if h <= 0 {
		return 0
	}
	return dist / h
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	if steps <= 0 || height <= 0 {
		return 0
	}
	stepLen := height * stepLengthCoefficient // длина шага в метрах
	return float64(steps) * stepLen / float64(mInKm)
}
