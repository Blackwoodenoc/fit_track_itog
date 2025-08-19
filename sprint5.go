package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	K1 = 0.035
	K2 = 0.029
)

var (
	Format     = "20060102 15:04:05" // формат даты и времени
	StepLength = 0.65                // длина шага в метрах
	Weight     = 75.0                // вес кг
	Height     = 1.75                // рост м
	Speed      = 1.39                // скорость м/с
)

func parsePackage(data string) (t time.Time, steps int, ok bool) {
	ds := strings.Split(data, ",")
	if len(ds) != 2 {
		return
	}
	var err error
	// получаем время time.Time
	t, err = time.Parse(Format, strings.TrimSpace(ds[0]))
	if err != nil {
		return
	}
	// получаем количество шагов
	steps, err = strconv.Atoi(strings.TrimSpace(ds[1]))
	if err != nil || steps < 0 {
		return
	}
	ok = true
	return t, steps, ok
}

func stepsDay(storage []string) int {
	total := 0
	for _, i := range storage {
		_, steps, ok := parsePackage(i)
		if !ok {
			return 0
		}
		total += steps
	}
	return total
}

func calories(distance float64) float64 {
	return (K1*Weight + (Speed*Speed/Height)*K2*Weight) * (distance / Speed / 60)
}

func achievement(distance float64) string {
	km := distance / 1000
	switch {
	case km >= 6.5:
		return "Отличный результат! Цель достигнута."
	case km >= 3.9:
		return "Неплохо! День был продуктивный."
	case km >= 2:
		return "Завтра наверстаем!"
	default:
		return "Лежать тоже полезно. Главное — участие, а не победа!"
	}
}

func showMessage(s string) {
	fmt.Println(s)
}

func AcceptPackage(data string, storage []string) []string {
	t, steps, ok := parsePackage(data)
	if !ok {
		showMessage("ошибочный формат пакета")
		return storage
	}
	if steps <= 0 {
		showMessage("ошибочный формат пакета")
		return storage
	}

	now := time.Now().UTC()
	if t.Day() != now.Day() || t.Month() != now.Month() || t.Year() != now.Year() {
		showMessage(`неверный день`)
		return storage
	}

	if t.After(now) {
		showMessage(`некорректное значение времени`)
		return storage
	}

	if len(storage) > 0 {
		lastTime, _, ok := parsePackage(storage[len(storage)-1])
		if !ok {
			showMessage("ошибочный формат пакета")
			return storage
		}
		if t.Before(lastTime) {
			showMessage(`некорректное значение времени`)
			return storage
		}
	}

	storage = append(storage, data)
	totalSteps := stepsDay(storage)
	distance := float64(totalSteps) * StepLength
	cal := calories(distance)
	motivation := achievement(distance)

	message := fmt.Sprintf(
		`Время: %s.
Количество шагов за сегодня: %d.
Дистанция составила %.2f км.
Вы сожгли %.2f ккал.
%s`,
		t.Format("15:04:05"),
		totalSteps,
		distance/1000,
		cal,
		motivation,
	)

	showMessage(message)
	return storage
}

func main() {
	now := time.Now().UTC()
	today := now.Format("20060102")

	input := []string{
		"00:11:33,100",
		"01:41:03,-100",
		",3456",
		"12:40:00, 3456",
		"something is wrong",
		"02:11:34,678",
		"02:11:34,792",
		"17:01:30,1078",
		"03:25:59,7830",
		"04:00:46,5325",
		"04:45:21,3123",
	}

	var storage []string
	for _, v := range input {
		storage = AcceptPackage(today+" "+v, storage)
	}
}