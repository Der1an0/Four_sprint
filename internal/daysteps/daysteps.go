package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// Разделяем строку
	parts := strings.Split(data, ",")

	// Проверяем, чтобы длина слайса была равна 2
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("неверный формат данных, ожидается: 'шаги, продолжительность'")
	}

	// Проверяем наличие пробелов в исходной строке ДО обработки
	if strings.ContainsAny(data, " \t\n\r") {
		return 0, 0, fmt.Errorf("неверный формат: пробелы не допускаются")
	}

	// Преобразуем количество шагов в int
	stepsStr := strings.TrimSpace(parts[0])

	// Проверяем на нечисловые символы и пробелы
	for i, char := range stepsStr {
		if i == 0 && char == '+' {
			continue // разрешаем плюс в начале
		}
		if !unicode.IsDigit(char) {
			return 0, 0, fmt.Errorf("неверный формат количества шагов: содержит нечисловые символы")
		}
	}
	cleanStepsStr := strings.TrimPrefix(stepsStr, "+")
	steps, err := strconv.Atoi(cleanStepsStr)
	if err != nil {
		return 0, 0, fmt.Errorf("неверный формат количества шагов: %w", err)
	}

	// Проверяем, что количество шагов больше нуля
	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов должно быть больше 0")
	}

	// Преобразуем второй элемент слайса во время
	durationStr := strings.TrimSpace(parts[1])
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, 0, fmt.Errorf("неверный формат продолжительности")
	}

	// Проверяем, что продолжительность положительная
	if duration <= 0 {
		return 0, 0, fmt.Errorf("продолжительность должна быть больше 0")
	}

	// Если все прошло без ошибок
	return steps, duration, nil

}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)

	// Получаем данные о количестве шагов и продолжительности
	if err != nil {
		log.Println("ошибка получения данных:", err)
		return ""
	}

	// Проверяем, что количество шагов больше нуля
	if steps <= 0 {
		log.Println("количество шагов должно быть положительным")
		return ""
	}

	// Вычисляем дистанцию в метрах
	distanceMeters := float64(steps) * stepLength

	// Переводим дистанцию в киллометры
	distanceKm := distanceMeters / mInKm

	// Вычисляем количество калорий
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distanceKm, calories)

	return result

}
