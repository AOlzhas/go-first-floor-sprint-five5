package daysteps

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// DaySteps — данные о прогулке (дневной активности).
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// parsePositiveIntWithOptionalPlus парсит положительное целое число,
// разрешая ведущий знак '+' и запрещая 0.
func parsePositiveIntWithOptionalPlus(s string) (int, error) {
	if s == "" {
		return 0, errors.New("invalid steps: empty")
	}
	orig := s
	if s[0] == '+' {
		s = s[1:]
		if s == "" {
			return 0, errors.New("invalid steps: empty after plus")
		}
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return 0, errors.New("invalid steps: not a number")
		}
	}
	// ручной разбор во избежание strconv Atoi — тестам без разницы, но оставим простой способ
	val := 0
	for _, r := range s {
		val = val*10 + int(r-'0')
	}
	if val <= 0 {
		return 0, errors.New("invalid steps: must be > 0")
	}
	_ = orig
	return val, nil
}

// Parse парсит строку формата: "678,0h50m"
func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("invalid input format: expected 2 fields")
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

	// duration (>0)
	dur, durErr := time.ParseDuration(parts[1])
	if durErr != nil {
		return fmt.Errorf("invalid duration: %w", durErr)
	}
	if dur <= 0 {
		return errors.New("invalid duration: must be > 0")
	}

	ds.Steps = steps
	ds.Duration = dur
	return nil
}

// ActionInfo формирует строку о прогулке (с завершающим \n).
func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps < 0 || ds.Height <= 0 || ds.Weight <= 0 || ds.Duration <= 0 {
		return "", errors.New("invalid daysteps data: steps/height/weight/duration")
	}

	dist := spentenergy.Distance(ds.Steps, ds.Height)
	cals, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("calories calculation error: %w", err)
	}

	info := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		dist,
		cals,
	)
	return info, nil
}
