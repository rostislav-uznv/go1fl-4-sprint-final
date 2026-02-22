package spentcalories

import (
	"fmt"
	"log"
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

func parseTraining(data string) (int, string, time.Duration, error) {
	dataSplit := strings.Split(data, ",")
	if len(dataSplit) != 3 {
		return 0, "", time.Duration(0), fmt.Errorf("количество данных не равно трём")
	}
	steps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		return 0, "", time.Duration(0), err
	}
	if steps <= 0 {
		return 0, "", time.Duration(0), fmt.Errorf("количество шагов должно быть больше нуля")
	}
	activity := dataSplit[1]
	duration, err := time.ParseDuration(dataSplit[2])
	if err != nil {
		return 0, "", time.Duration(0), err
	}
	if duration <= 0 {
		return 0, "", time.Duration(0), fmt.Errorf("длительность должна быть больше нуля")
	}
	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	stepLen := height * stepLengthCoefficient
	dist := (float64(steps) * stepLen) / mInKm
	return dist
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration.Seconds() <= 0 {
		return 0
	}
	dist := distance(steps, height)
	speed := dist / duration.Hours()
	return speed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	//activity = strings.ToLower(activity)
	var spentCalories float64
	var result string
	distance := distance(steps, height)
	meanSpeed := meanSpeed(steps, height, duration)

	switch activity {
	case "Бег":
		spentCalories, err = RunningSpentCalories(steps, weight, height, duration)

		if err != nil {
			log.Println(err)
			return "", err
		}

	case "Ходьба":
		spentCalories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		err := fmt.Errorf("неизвестный тип тренировки")
		log.Println(err)
		return "", err
	}

	result = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, duration.Hours(), distance, meanSpeed, spentCalories)
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть больше 0")
	}
	if duration <= time.Duration(0) {
		return 0, fmt.Errorf("длительность тренировки должна быть больше 0")
	}

	meanSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	return (weight * meanSpeed * durationInMinutes) / minInH, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть больше 0")
	}
	if duration <= time.Duration(0) {
		return 0, fmt.Errorf("длительность тренировки должна быть больше 0")
	}

	meanSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	spentCalories := ((weight * meanSpeed * durationInMinutes) / minInH) * walkingCaloriesCoefficient
	return spentCalories, nil
}
