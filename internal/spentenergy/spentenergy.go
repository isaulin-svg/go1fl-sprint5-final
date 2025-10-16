package spentenergy

import (
	"fmt"
	"time"
)

const (
	mInKm                      = 1000
	minInH                     = 60
	stepLengthCoefficient      = 0.45
	walkingCaloriesCoefficient = 0.5
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("input error")
	}
	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("input error")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("invalid time value")
	}
	averageSpeed := MeanSpeed(steps, height, duration)
	callories := (duration.Minutes() * weight * averageSpeed) / minInH
	walkingCallories := callories * walkingCaloriesCoefficient
	return walkingCallories, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("input error")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("invalid time value")
	}
	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("input error")
	}
	averageSpeed := MeanSpeed(steps, height, duration)
	durationInMinut := duration.Minutes()
	callories := (weight * averageSpeed * durationInMinut) / minInH
	return callories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	if steps < 0 {
		return 0
	}
	dist := Distance(steps, height)

	averageSpeed := dist / duration.Hours()
	return averageSpeed
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	if steps < 0 {
		return 0
	}
	strideLength := height * stepLengthCoefficient
	distanceInM := float64(steps) * strideLength
	distanceInKm := distanceInM / float64(mInKm)
	return distanceInKm
}
