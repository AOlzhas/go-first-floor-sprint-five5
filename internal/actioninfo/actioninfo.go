package actioninfo

import (
	"fmt"
	"log"
)

// DataParser — общий интерфейс для Training и DaySteps.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info перебирает датасет, парсит и печатает информацию.
// Ошибки логируются и не останавливают цикл.
func Info(dataset []string, dp DataParser) {
	for _, row := range dataset {
		if err := dp.Parse(row); err != nil {
			log.Printf("parse error: %v", err)
			continue
		}
		out, err := dp.ActionInfo()
		if err != nil {
			log.Printf("action info error: %v", err)
			continue
		}
		fmt.Println(out)
	}
}
