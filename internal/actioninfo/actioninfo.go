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
	for _, v := range dataset {
		if err := dp.Parse(v); err != nil {
			log.Printf("ошибка получения информации по строке %q: %v", v, err)
			continue
		}

		print, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка получения информации по строке %q: %v", v, err)
			continue
		}
		fmt.Println(print)
	}
}
