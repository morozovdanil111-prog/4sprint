package spentcalories

import (
  "fmt"
  "strconv"
  "strings"
  "time"
)

const (
  mInKm                      = 1000 // метров в километре
  minInH                     = 60   // минут в часе
  stepLengthCoefficient      = 0.45 // коэффициент для расчёта длины шага
  walkingCaloriesCoefficient = 0.5  // коэффициент для ходьбы
)

// distance рассчитывает дистанцию в км
func distance(steps int, height float64) float64 {
  if steps <= 0 || height <= 0 {
    return 0
  }
  stepLen := height * stepLengthCoefficient
  distanceMeters := float64(steps) * stepLen
  return distanceMeters / mInKm
}

// meanSpeed рассчитывает среднюю скорость (км/ч)
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
  if steps <= 0 || height <= 0 || duration <= 0 {
    return 0
  }
  distKm := distance(steps, height)
  hours := duration.Hours()
  return distKm / hours
}

// RunningSpentCalories рассчитывает калории для бега
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
  if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
    return 0, fmt.Errorf(
      "недопустимые параметры: шаги=%d, вес=%.2f, рост=%.2f, длительность=%v",
      steps, weight, height, duration,
    )
  }

  speed := meanSpeed(steps, height, duration)
  minutes := duration.Minutes()
  calories := (weight * speed * minutes) / minInH
  return calories, nil
}

// WalkingSpentCalories рассчитывает калории для ходьбы
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
  calories, err := RunningSpentCalories(steps, weight, height, duration)
  if err != nil {
    return 0, err
  }
  return calories * walkingCaloriesCoefficient, nil
}

// parseTraining разбирает строку "шаги,тип,длительность"
func parseTraining(data string) (int, string, time.Duration, error) {
  data = strings.Join(strings.Fields(data), ",")
  if data == "" {
    return 0, "", 0, fmt.Errorf("входные данные не могут быть пустыми")
  }

  parts := strings.Split(data, ",")
  if len(parts) != 3 {
    return 0, "", 0, fmt.Errorf(
      "неверный формат данных: ожидается 3 части, получено %d", len(parts))
  }

  steps, err := strconv.Atoi(parts[0])
  if err != nil {
    return 0, "", 0, fmt.Errorf("ошибка преобразования шагов: %v", err)
  }
  if steps <= 0 {
    return 0, "", 0, fmt.Errorf("количество шагов должно быть > 0")
  }

  activity := strings.TrimSpace(parts[1])
  if activity == "" {
    return 0, "", 0, fmt.Errorf("тип тренировки не может быть пустым")
  }

  duration, err := time.ParseDuration(parts[2])
  if err != nil {
    return 0, "", 0, fmt.Errorf("ошибка парсинга длительности: %v", err)
  }
  if duration <= 0 {
    return 0, "", 0, fmt.Errorf("продолжительность должна быть > 0")
  }

  return steps, activity, duration, nil
}

// TrainingInfo формирует полный отчёт о тренировке
func TrainingInfo(data string, weight, height float64) (string, error) {
  steps, activity, duration, err := parseTraining(data)
  if err != nil {
    return "", err
  }

  distKm := distance(steps, height)
  speed := meanSpeed(steps, height, duration)

  var calories float64
  switch activity {
  case "Ходьба":
    calories, err = WalkingSpentCalories(steps, weight, height, duration)
  case "Бег":
    calories, err = RunningSpentCalories(steps, weight, height, duration)
  default:
    return "", fmt.Errorf("неизвестный тип тренировки: %s", activity)
  }
  if err != nil {
    return "", err
  }

  return fmt.Sprintf(
    "Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
    activity,
    duration.Hours(),
    distKm,
    speed,
    calories,
  ), nil
}