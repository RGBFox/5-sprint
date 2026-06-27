package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, b := range dataset {
		err := dp.Parse(b)
		if err != nil {
			log.Println(err)
			break
		}
		result, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			break
		}
		fmt.Println(result)

	}
}
