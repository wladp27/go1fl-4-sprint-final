package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (countStep int, durationTime time.Duration, err error) {
	var sliсeData = strings.Split(data, `,`)
	if len(sliсeData) != 2 {
		return 0, 0, fmt.Errorf("Количество полученных данных не соотвествует 2 и равно %d", len(sliсeData))
	}
	countStep, err = strconv.Atoi(sliсeData[0])
	if err != nil {
		return 0, 0, err
	}
	if countStep <= 0 {
		return 0, 0, fmt.Errorf("количество шагов должно быть положительным, получено %d", countStep)
	}
	durationTime, err = time.ParseDuration(sliсeData[1])
	if err != nil {
		return 0, 0, err
	}
	if durationTime <= 0 {
		return 0, 0, fmt.Errorf("неверная продолжительность, меньше либо равно 0")
	}
	return countStep, durationTime, nil
}

func DayActionInfo(data string, weight, height float64) string {
	countStep, duration, err := parsePackage(data)
	if err != nil {
		return ""
	}
	distance := (float64(countStep) * stepLength) / float64(mInKm)
	countСalorie, err := spentcalories.WalkingSpentCalories(countStep, weight, height, duration)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", countStep, distance, countСalorie)
}
