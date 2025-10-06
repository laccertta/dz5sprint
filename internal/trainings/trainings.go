package trainings

import (
 "errors"
 "fmt"
 "strconv"
 "strings"
 "time"

 "github.com/Yandex-Practicum/tracker/internal/personaldata"
 "github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
    Steps        int
    TrainingType string
    Duration     time.Duration

    personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",") //Алгоритм 1.
    if len(parts) != 3 { //Алгоритм 2.
    return errors.New("неверный формат строки тренировки")
 }
    stepsStr := strings.TrimSpace(parts[0]) //Алгоритм 3.
    typeStr := strings.TrimSpace(parts[1])
    durationStr := strings.TrimSpace(parts[2])

    steps, err := strconv.Atoi(stepsStr) //Алгоритм 3.
 if err != nil {
  return fmt.Errorf("ошибка преобразования шагов: %w", err)
 }
 if steps <= 0 {
     return errors.New("количество шагов должно быть больше нуля")
}

 t.Steps = steps

 t.TrainingType = typeStr //Алгоритм 4.

 
    duration, err := time.ParseDuration(durationStr) //Алгоритм 5.
 if err != nil {
  return fmt.Errorf("ошибка преобразования длительности: %w", err)
 }
  if duration <= 0 {
        return errors.New("длительность должна быть больше нуля")
    }
 t.Duration = duration

 return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(t.Steps, t.Personal.Height) //Алгоритм 1.
    speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration) //Алгоритм 2.

	//Алгоритм 3:
 var calories float64
 var err error

 switch strings.ToLower(t.TrainingType) {
 case "бег":
  calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
  if err != nil {
   return "", fmt.Errorf("ошибка расчета калорий при беге: %w", err) //Алгоритм 5.
  }
 case "ходьба":
  calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
  if err != nil {
   return "", fmt.Errorf("ошибка расчета калорий при ходьбе: %w", err) //Алгоритм 5.
  }
 default:
  return "", errors.New("неизвестный тип тренировки") //Алгоритм 5.
 }

 info := fmt.Sprintf( //Алгоритм 4.
  "Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
  t.TrainingType,
  t.Duration.Hours(),
  distance,
  speed,
  calories,
 )

 return info, nil
}
