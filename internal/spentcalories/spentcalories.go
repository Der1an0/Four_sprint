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
	// Разделяем строку
	parts := strings.Split(data, ",")

	// Проверяем длину
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("неверный формат данных")
	}

	// Преобразуем количество шагов в int
	stepsStr := strings.TrimSpace(parts[0])
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, "", 0, fmt.Errorf("неверный формат количества шагов")
	}

	// Проверяем, что количество шагов больше нуля
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов должно быть больше 0")
	}

	// Проверяем вид активности
	activityType := strings.TrimSpace(parts[1])
	if activityType == "" {
		return 0, "", 0, fmt.Errorf("вид активности не может быть пустым")
	}

	// Преобразуем время в time.Duration
	durationStr := strings.TrimSpace(parts[2])
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, "", 0, fmt.Errorf("певерный формат продолжительности")
	}

	// Проверяем, что продолжительность положительная
	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность должна быть больше 0")
	}
	// Если все прошло без ошибок
	return steps, activityType, duration, nil
}

func distance(steps int, height float64) float64 {
	// Расчитываем длину шага
	stepLength := height * stepLengthCoefficient

	// Дистанция в метрах
	distanceMeters := float64(steps) * stepLength

	// Переводим дистанцию в километры
	distanceKm := distanceMeters / mInKm
	return distanceKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// Проверяем что продолжительность больше нуля
	if duration <= 0 {
		return 0
	}

	// Вычисляем дистанцию
	dist := distance(steps, height)

	// Переводим время в часы
	hours := duration.Hours()

	// Вычисляем и возвращаем среднюю скорость
	meanSpeed := dist / hours
	return meanSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// Получаем значения из строки
	steps, activityType, duration, err := parseTraining(data)
	if err != nil {
		log.Println("Ошибка парсинга:", err)
		return "", nil
	}
	// Проверяем данные на корректность
	if weight <= 0 {
		return "", fmt.Errorf("неверные параметры веса")
	}

	if height <= 0 {
		return "", fmt.Errorf("неверные параметры роста")
	}
	// Создаем константу для обработки ошибок калорий и
	var caloriesErr error
	var distanceKm, speed, calories float64

	// Обрабатываем разные виды тренировок
	switch activityType {
	case "Бег", "бег":
		distanceKm = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		calories, caloriesErr = RunningSpentCalories(steps, weight, height, duration)

	case "Ходьба", "ходьба":
		distanceKm = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		calories, caloriesErr = WalkingSpentCalories(steps, weight, height, duration)

	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", activityType)
	}
	if caloriesErr != nil {
		log.Println("Ошибка расчета калорий:", caloriesErr)
		return "", caloriesErr
	}

	// Форматируем результат
	durationHours := duration.Hours()
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f",
		activityType, durationHours, distanceKm, speed, calories)
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем входные данные на корректность
	if steps <= 0 {
		return 0, fmt.Errorf("неверные параметры шагов")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("неверные параметры веса")
	}

	if height <= 0 {
		return 0, fmt.Errorf("неверные параметры роста")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("неверные параметры продолжительности")
	}
	// Вычисляем среднюю скорость
	meanSpeed := meanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationMinutes := duration.Minutes()

	// Расчитываем калории
	calories := (weight * meanSpeed * durationMinutes) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверяем входные данные на корректность
	if steps <= 0 {
		return 0, fmt.Errorf("неверные параметры шагов")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("неверные параметры веса")
	}

	if height <= 0 {
		return 0, fmt.Errorf("неверные параметры роста")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("неверные параметры продолжительности")
	}
	// Вычисляем среднюю скорость
	meanSpeed := meanSpeed(steps, height, duration)

	// Переводим продолжительность в минуты
	durationMinutes := duration.Minutes()

	// Расчитываем калории
	calories := (weight * meanSpeed * durationMinutes) / minInH

	// Рассчитываем калории при ходьбе
	walkingCalories := calories * walkingCaloriesCoefficient
	return walkingCalories, nil
}
