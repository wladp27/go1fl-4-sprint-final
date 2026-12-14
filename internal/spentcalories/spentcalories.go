package spentcalories

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (countStep int, typeSport string, durationTime time.Duration, err error) {
	var sliсeData = strings.Split(data, ",")
	if len(sliсeData) != 3 {
		return 0, "", 0, fmt.Errorf("Количество полученных данных не соотвествует 3 и равно %d", len(sliсeData))
	}
	if sliсeData[1] == "" {
		return 0, "", 0, fmt.Errorf("Получена пустая строка")
	}
	countStep, err = strconv.Atoi(sliсeData[0])
	if err != nil {
		return 0, "", 0, err
	}
	if countStep <= 0 {
		return 0, "", 0, fmt.Errorf("неверная количество шагов, меньше либо равно 0")
	}
	durationTime, err = time.ParseDuration(sliсeData[2])
	if err != nil {
		return 0, "", 0, err
	}
	if durationTime <= 0 {
		return 0, "", 0, fmt.Errorf("неверная продолжительность, меньше либо равно 0")
	}
	return countStep, sliсeData[1], durationTime, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return distance(steps, height) / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	countStep, typeSport, durationTime, err := parseTraining(data)
	var calories float64
	if err != nil {
		return "", err
	}
	switch typeSport {
	case "Бег":
		calories, err = RunningSpentCalories(countStep, weight, height, durationTime)
	case "Ходьба":
		calories, err = WalkingSpentCalories(countStep, weight, height, durationTime)
	default:
		err = fmt.Errorf("неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		typeSport,
		durationTime.Hours(),
		distance(countStep, height),
		meanSpeed(countStep, height, durationTime),
		calories,
	), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение шагов = %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение веса %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение роста %.2f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение проложительности времени %d", duration)
	}
	return (weight * meanSpeed(steps, height, duration) * duration.Minutes()) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение шагов = %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение веса %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение роста %.2f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Введено некоторектоне значение проложительности времени %d", duration)
	}
	return (weight * meanSpeed(steps, height, duration)) * duration.Minutes() / minInH * walkingCaloriesCoefficient, nil
}
