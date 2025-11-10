package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	spentCalories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	return spentCalories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if (weight <= 0 || height <= 0) {
		return 0, fmt.Errorf("argument of weight or height <= 0")
	}
	if steps <= 0 {
		return 0, fmt.Errorf("number of steps is less or equal than 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration <= 0")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationMin := duration.Minutes()
	spentCalories := (weight * meanSpeed * durationMin) / minInH
	return spentCalories, nil 
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}

	distance := Distance(steps, height)
	return distance / (duration.Hours())
}

func Distance(steps int, height float64) float64 {
	stepLen := height * stepLengthCoefficient
	distanceM := stepLen * float64(steps)
	return distanceM / mInKm
}
