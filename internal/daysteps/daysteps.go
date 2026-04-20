package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")

	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("Некорректный формат данных")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("Некорректное значение шагов: %w", err)
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("Количество шагов не может быть отрицательным")
	}
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("Некорректное значение продолжительности: %w", err)
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("Продолжительность не может быть отрицательной")
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Printf("Не получилось получить информацию о дне: %v", err)
		return ""
	}
	if steps <= 0 {
		log.Printf("Не получилось получить информацию о дне: количество шагов=%d", steps)
		return ""
	}
	if duration <= 0 {
		log.Printf("Не получилось получить информацию о дне: продолжительность=%v", duration)
		return ""
	}
	distanceMeters := float64(steps) * stepLength
	distanceKm := distanceMeters / mInKm
	stepLenForCalories := height * 0.45
	distForCalories := float64(steps) * stepLenForCalories / mInKm
	var speed float64
	if duration.Hours() > 0 {
		speed = distForCalories / duration.Hours()
	} else {
		speed = 0
	}
	calories := 0.5 * weight * duration.Hours() * speed
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceKm, calories)
}
