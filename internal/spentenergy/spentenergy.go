package spentenergy

import (
	"errors"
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
	if steps <= 0 {
		return 0, errors.New("steps must be positive")
	}

	if weight <= 0 {
		return 0, errors.New("weight must be positive")
	}

	if height <= 0 {
		return 0, errors.New("height must be positive")
	}

	if duration <= 0 {
		return 0, errors.New("duration must be positive")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return ((weight * meanSpeed * durationInMinutes) / minInH) * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("steps must be positive")
	}

	if weight <= 0 {
		return 0, errors.New("weight must be positive")
	}

	if height <= 0 {
		return 0, errors.New("height must be positive")
	}

	if duration <= 0 {
		return 0, errors.New("duration must be positive")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * meanSpeed * durationInMinutes) / minInH, nil

}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps < 0 {
		return 0
	}

	distanceKm := Distance(steps, height)
	durationHours := duration.Hours()

	return distanceKm / durationHours

}

func Distance(steps int, height float64) float64 {
	step := height * stepLengthCoefficient
	distanceMeters := step * float64(steps)

	return distanceMeters / mInKm
}
