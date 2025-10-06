package daysteps

import (
    "errors"
    "fmt"
    "strconv"
    "strings"
    "time"

    "github.com/Yandex-Practicum/tracker/internal/personaldata"
    "github.com/Yandex-Practicum/tracker/internal/spentenergy"
)


type DaySteps struct {
	// TODO: добавить поля
	Steps    int
    Duration time.Duration
    personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")
    if len(parts) != 2 {
        return errors.New("неверный формат строки прогулки")
    }

    stepsStr := parts[0]
    durationStr := strings.TrimSpace(parts[1])
  
     if strings.Contains(stepsStr, " ") { 
        return errors.New("ошибка: пробелы в количестве шагов недопустимы")
    }

    steps, err := strconv.Atoi(stepsStr)
    if err != nil {
        return fmt.Errorf("ошибка преобразования шагов: %w", err)
    }
    if steps <= 0 {
        return errors.New("количество шагов должно быть больше нуля")
    }
    ds.Steps = steps

    duration, err := time.ParseDuration(durationStr)
    if err != nil {
        return fmt.Errorf("ошибка преобразования длительности: %w", err)
    }
    if duration <= 0 {
        return errors.New("длительность должна быть больше нуля")
    }
    ds.Duration = duration

    return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	 distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)//Алгоритм 1.

    calories, err := spentenergy.WalkingSpentCalories(//Алгоритм 2.
        ds.Steps,
        ds.Personal.Weight,
        ds.Personal.Height,
        ds.Duration,
    )
    if err != nil {
        return "", fmt.Errorf("ошибка расчета калорий: %w", err)
    }

    info := fmt.Sprintf( //Алгоритм 3.
        "Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
        ds.Steps,
        distance,
        calories,
    )

    return info, nil
}
