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

func parsePackage(data string) (int, time.Duration, error) {
	// Удаляем лишние пробелы и проверяем на пустую строку
	data = strings.TrimSpace(data)
	if data == "" {
		return 0, 0, fmt.Errorf("входные данные не могут быть пустыми")
	}

	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("неверный формат данных: ожидается 2 части, получено %d", len(parts))
	}

	stepsStr := strings.TrimSpace(parts[0])
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка преобразования шагов: %v", err)
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов должно быть > 0")
	}

	durationStr := strings.TrimSpace(parts[1](https://golang-blog.blogspot.com/2020/07/package-time-in-golang-duration-methods.html))

	// Проверяем, что durationStr не содержит URL или других посторонних данных
	if strings.Contains(durationStr, "http") || strings.Contains(durationStr, "https") {
		return 0, 0, fmt.Errorf("некорректный формат длительности: обнаружен URL в данных")
	}

	// Парсим длительность
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, 0, fmt.Errorf("ошибка парсинга длительности '%s': %v. Используйте формат Go duration (например, '1h30m')", durationStr, err)
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("продолжительность должна быть > 0")
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	if weight <= 0 || height <= 0 {
		return "Ошибка: вес и рост должны быть больше 0."
	}

	steps, duration, err := parsePackage(data)
	if err != nil {
		return fmt.Sprintf("Ошибка парсинга данных: %s", err.Error())
	}

	distanceMeters := float64(steps) * stepLength
	distanceKm := distanceMeters / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return fmt.Sprintf("Ошибка расчёта калорий: %s", err.Error())
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Сожгли калорий: %.2f\n",
		steps, distanceKm, calories)
}