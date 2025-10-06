package spentenergy

import (
	"time"
	"errors"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	 if steps <= 0 || height <= 0 {
    return 0
}
 stepLength := height * stepLengthCoefficient   
 distanceMeters := float64(steps) * stepLength  
 return distanceMeters / mInKm                  
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	 if steps <= 0 || height <= 0 || duration <= 0 { //Алгоритм 1.
    return 0
 }

      distance := Distance(steps, height)  //Алгоритм 2.          
      hours := duration.Hours()                      
      if hours <= 0 {
    return 0
 }

      return distance / hours    //Алгоритм 3.
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	 if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {//Алгоритм 1.
    return 0, errors.New("некорректные параметры для ходьбы")
 }

 speed := MeanSpeed(steps, height, duration)     //Алгоритм 2.     
 durationMin := duration.Minutes()                    

 calories := ((weight * speed * durationMin) / minInH) * walkingCaloriesCoefficient //Алгоритм 3, 4.
 return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	 if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {//Алгоритм 1.
    return 0, errors.New("некорректные параметры для бега")
 }

 speed := MeanSpeed(steps, height, duration)          //Алгоритм 2.
 durationMin := duration.Minutes()                   

 calories := (weight * speed * durationMin) / minInH  //Алгоритм 3, 4.
 return calories, nil
}