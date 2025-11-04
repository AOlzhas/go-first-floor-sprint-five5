package trainings

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// Training — данные о тренировке.
type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// parsePositiveIntWithOptionalPlus — как в daysteps: разрешаем '+', запрещаем 0.
func parsePositiveIntWithOptionalPlus(s string) (int, error) {
	if s == "" {
		return 0, errors.New("invalid steps: empty")
	}
	if s[0] == '+' {
		s = s[1:]
		if s == "" {
			return 0, errors.New("invalid steps: empty after plus")
		}
	}
	val := 0
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return 0, errors.New("invalid steps: not a number")
		}
		val = val*10 + int(r-'0')
	}
	if val <= 0 {
		return 0, errors.New("invalid steps: must be > 0")
	}
	return val, nil
}

// Parse парсит строку формата: "3456,Ходьба,3h00m"
// ВАЖНО: тип тренировки теперь НЕ валидируем — парсер должен принять и "Плавание".
func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return errors.New("invalid input format: expected 3 fields")
	}

	// строго запрещаем ведущие/замыкающие пробелы
	for i := range parts {
		if parts[i] != strings.TrimSpace(parts[i]) {
			return errors.New("invalid input: tokens must not contain leading/trailing spaces")
		}
	}

	// steps (>0, допускаем '+')
	steps, err := parsePositiveIntWithOptionalPlus(parts[0])
	if err != nil {
		return err
	}

	// training type — принимаем как есть (но пустую строку не допускаем)
	tt := parts[1]
	if tt == "" {
		return errors.New("invalid training type: empty")
	}

	// duration (>0)
	durStr := parts[2]
	dur, durErr := time.ParseDuration(durStr)
	if durErr != nil {
		return fmt.Errorf("invalid duration: %w", durErr)
	}
	if dur <= 0 {
		return errors.New("invalid duration: must be > 0")
	}

	t.Steps = steps
	t.TrainingType = tt
	t.Duration = dur
	return nil
}

// ActionInfo формирует строку с данными о тренировке (с завершающим \n).
func (t Training) ActionInfo() (string, error) {
	// базовая валидация полей
	if t.Steps < 0 || t.Height <= 0 || t.Weight <= 0 || t.Duration <= 0 {
		return "", errors.New("invalid training data: steps/height/weight/duration")
	}

	dist := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var cals float64
	var err error
	switch t.TrainingType {
	case "Бег":
		cals, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		cals, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		return "", fmt.Errorf("calories calculation error: %w", err)
	}

	info := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		dist,
		speed,
		cals,
	)
	return info, nil
}
