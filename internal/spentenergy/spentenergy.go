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
		return 0, errors.New("кол-во шагов не может быть <= 0")
	}
	if weight <= 0 {
		return 0, errors.New("вес не может быть <= 0")
	}
	if height <= 0 {
		return 0, errors.New("рост не может быть <= 0")
	}
	if duration <= 0 {
		return 0, errors.New("длительность не может быть <= 0")
	}
	avgSpeedForWalking := MeanSpeed(steps, height, duration)
	durInMin := duration.Minutes()
	formula := (weight * avgSpeedForWalking * durInMin) / minInH
	walkingCalories := formula * walkingCaloriesCoefficient
	return walkingCalories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("кол-во шагов не может быть <= 0")
	}
	if weight <= 0 {
		return 0, errors.New("вес не может быть <= 0")
	}
	if height <= 0 {
		return 0, errors.New("рост не может быть <= 0")
	}
	if duration <= 0 {
		return 0, errors.New("длительность не может быть <= 0")
	}
	avgSpeedForRunning := MeanSpeed(steps, height, duration)
	durationMin := duration.Minutes()
	runningCalories := (weight * avgSpeedForRunning * durationMin) / minInH
	return runningCalories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}
	distanceForSpeed := Distance(steps, height)
	avgSpeed := distanceForSpeed / duration.Hours()
	return avgSpeed

}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distance := (stepLength * float64(steps)) / mInKm
	return distance
}
