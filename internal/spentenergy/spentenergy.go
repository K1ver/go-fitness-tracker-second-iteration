package spentenergy

import (
	"errors"
	"fmt"
	"time"
)

// ErrWrongArgument не правильный аргумент
var ErrWrongArgument = errors.New("wrong argument")

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // Количество метров в километре.
	minInH                     = 60   // Количество минут в часе.
	stepLengthCoefficient      = 0.45 // Коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // Коэффициент для расчета калорий при ходьбе.
)

func checkArgumentsForSpentCalories(steps int, weight, height float64, duration time.Duration) error {
	if steps <= 0 {
		return fmt.Errorf("%w: steps must be greater than zero", ErrWrongArgument)
	}
	if weight <= 0 {
		return fmt.Errorf("%w: weight must be greater than zero", ErrWrongArgument)
	}
	if height <= 0 {
		return fmt.Errorf("%w: height must be greater than zero", ErrWrongArgument)
	}
	if duration <= time.Duration(0) {
		return fmt.Errorf("%w: duration must be greater than zero", ErrWrongArgument)
	}
	return nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	err := checkArgumentsForSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	avgSpeed := MeanSpeed(steps, height, duration)

	spentCalories := (weight * avgSpeed * duration.Minutes()) / minInH * walkingCaloriesCoefficient
	return spentCalories, nil
}

// RunningSpentCalories функция подсчета калорий при беге
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	err := checkArgumentsForSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	avgSpeed := MeanSpeed(steps, height, duration)

	spentCalories := (weight * avgSpeed * duration.Minutes()) / minInH
	return spentCalories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= time.Duration(0) {
		return 0
	}
	if steps <= 0 {
		return 0
	}
	distanceKm := Distance(steps, height)
	return distanceKm / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distanceKm := (float64(steps) * stepLength) / mInKm
	return distanceKm
}
