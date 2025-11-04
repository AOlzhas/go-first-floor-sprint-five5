package personaldata

import "fmt"

// Personal — персональные данные пользователя.
type Personal struct {
	Name   string  // имя пользователя
	Weight float64 // вес (кг)
	Height float64 // рост (м)
}

// Print выводит данные в требуемом формате.
func (p Personal) Print() {
	fmt.Printf("Имя: %s\n", p.Name)
	fmt.Printf("Вес: %.2f кг.\n", p.Weight)
	fmt.Printf("Рост: %.2f м.\n", p.Height)
}
