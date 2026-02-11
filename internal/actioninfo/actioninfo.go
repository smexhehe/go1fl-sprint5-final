package actioninfo

import (
	"errors"
	"fmt"
	"log"
)

type DataParser interface {
	Parse(dataString string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if d := dp.Parse(data); d != nil {
			log.Println(errors.New("Неверный формат"), d)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Println(errors.New("Неверный формат"))
		}

		fmt.Println(info)
	}
}
