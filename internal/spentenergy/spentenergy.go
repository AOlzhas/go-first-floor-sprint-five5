package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // корректирующий коэффициент для ходьбы.
)

// Distance рассчитывает дистанцию (км) по шагам и росту (м).
func Distance(steps int, height float64) float64 {
	if steps <= 0 || height <= 0 {
		return 0
	}
	stepLen := height * stepLengthCoefficient        // длина шага в метрах
	return float64(steps) * stepLen / float64(mInKm) // км
}

// MeanSpeed возвращает среднюю скорость (км/ч).
// По ТЗ: отрицательные шаги, height<=0, duration<=0 → 0.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps < 0 || height <= 0 {
		return 0
	}
	distKm := Distance(steps, height)
	hours := duration.Hours()
	if hours <= 0 {
		return 0
	}
	return distKm / hours
}

// RunningSpentCalories рассчитывает калории при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// По тестам шаги == 0 считаются некорректными (нужна ошибка).
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("invalid parameters: steps, weight, height, or duration")
	}
	speed := MeanSpeed(steps, height, duration) // км/ч
	mins := duration.Minutes()
	cals := (weight * speed * mins) / float64(minInH)
	return cals, nil
}

// WalkingSpentCalories рассчитывает калории при ходьбе (с коэффициентом).
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("invalid parameters: steps, weight, height, or duration")
	}
	speed := MeanSpeed(steps, height, duration) // км/ч
	mins := duration.Minutes()
	cals := (weight * speed * mins) / float64(minInH)
	return cals * walkingCaloriesCoefficient, nil
}
