package actioninfo

import "fmt"

type DataParser interface {
	// TODO: добавить методы
	ActionInfo() (string, error)
	Parse(string) error
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			fmt.Println(err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(info)
	}
}
