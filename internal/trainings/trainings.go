package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return errors.New("invalid input format")
	}
	// строгая проверка на лишние пробелы
	for i := range parts {
		if parts[i] != strings.TrimSpace(parts[i]) {
			return errors.New("invalid input: spaces")
		}
	}
	// steps (>0). strconv.Atoi допускает ведущий '+'
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("invalid steps")
	}
	// type — сохраняем как есть (валидируем в ActionInfo)
	tt := parts[1]
	if tt == "" {
		return errors.New("invalid training type")
	}
	// duration (>0)
	dur, err := time.ParseDuration(parts[2])
	if err != nil {
		return err
	}
	if dur <= 0 {
		return errors.New("invalid duration")
	}

	t.Steps = steps
	t.TrainingType = tt
	t.Duration = dur
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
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
		return "", err
	}

	out := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		dist,
		speed,
		cals,
	)
	_ = speed // скорость требуется по ТЗ, включена в вывод
	return out, nil
}
