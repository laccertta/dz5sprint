package actioninfo

import (
    "log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(datastring string) error 
    ActionInfo() (string, error)  
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	 for _, data := range dataset { //Алгоритм 1.
        
        err := dp.Parse(data) //Алгоритм 2.
        
        if err != nil {
            log.Printf("Ошибка парсинга строки '%s': %v", data, err)//Алгоритм 3.
            continue 
        }

        info, err := dp.ActionInfo()//Алгоритм 4.
        if err != nil {
            log.Printf("Ошибка формирования информации '%s': %v", data, err)
            continue
        }

        log.Println(info)
    }
}
