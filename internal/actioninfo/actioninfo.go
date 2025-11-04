package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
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
