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
  lenStep = 0.65  // длина шага в метрах
  mInKm   = 1000. // метров в километре
)

// parsePackage разбирает строку "шаги,длительность"
func parsePackage(data string) (int, time.Duration, error) {
  if data == "" {
    return 0, 0, fmt.Errorf("входные данные не могут быть пустыми")
  }

  // По тестам пробелы в начале/конце/внутри — это ошибка
  if strings.ContainsAny(data, " \t\n\r") {
    return 0, 0, fmt.Errorf("данные не должны содержать пробелы")
  }

  parts := strings.Split(data, ",")
  if len(parts) != 2 {
    return 0, 0, fmt.Errorf("неверный формат данных: ожидается 2 части, получено %d", len(parts))
  }

  steps, err := strconv.Atoi(parts[0])
  if err != nil {
    return 0, 0, fmt.Errorf("ошибка преобразования шагов: %v", err)
  }
  if steps <= 0 {
    return 0, 0, fmt.Errorf("количество шагов должно быть > 0")
  }

  duration, err := time.ParseDuration(parts[1])
  if err != nil {
    return 0, 0, fmt.Errorf("ошибка парсинга длительности: %v", err)
  }
  if duration <= 0 {
    return 0, 0, fmt.Errorf("продолжительность должна быть > 0")
  }

  return steps, duration, nil
}

// DayActionInfo формирует отчёт по дневной активности
func DayActionInfo(data string, weight, height float64) string {
  steps, duration, err := parsePackage(data)
  if err != nil {
    log.Println(err)
    return ""
  }

  // Дистанция по тестам НЕ зависит от роста
  distanceKm := (float64(steps) * lenStep) / mInKm

  calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
  if err != nil {
    log.Println(err)
    return ""
  }

  return fmt.Sprintf(
    "Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
    steps,
    distanceKm,
    calories,
  )
}