// Пакет daysteps отвечает за учёт активности в течение дня.
package daysteps

import (
	"fmt"
	"log"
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

// parsePackage функция принимает строку с данными,
// которая содержит количество шагов и продолжительность прогулки.
func parsePackage(data string) (int, time.Duration, error) {

	// Строка разделённая на слайс
	dataSplit := strings.Split(data, ",")

	if len(dataSplit) != 2 {
		return 0, time.Duration(0), fmt.Errorf("количество данных не равно 2")
	}

	steps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		return 0, time.Duration(0), err //fmt.Errorf("ошибка при конвертации количества шагов в число")
	}
	if steps <= 0 {
		return 0, time.Duration(0), fmt.Errorf("количество шагов должно быть больше нуля")
	}

	duration, err := time.ParseDuration(dataSplit[1])
	if err != nil {
		return 0, time.Duration(0), err //fmt.Errorf("ошибка при парсинге длительноси")
	}
	if duration <= 0 {
		return 0, time.Duration(0), fmt.Errorf("длительность должна быть больше нуля")
	}

	return steps, duration, nil

}

// DayActionInfo функция парсит строку с данными с помощью parsePackage(),
// вычисляет дистанцию в километрах и количество потраченных калорий
func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		//fmt.Println(err.Error())
		log.Println(err.Error())
		return ""
	}
	// if steps <= 0 {
	// 	return ""
	// }
	distInKm := (float64(steps) * stepLength) / mInKm
	spentCalories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		//fmt.Println(err.Error())
		log.Println(err.Error())
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distInKm, spentCalories)
}
