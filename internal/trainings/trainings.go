package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	personaldata.Personal
	Steps        int
	TrainingType string
	Duration     time.Duration
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	split := strings.Split(datastring, ",")
	if len(split) != 3 {
		return fmt.Errorf("ошибка: входящих переменных не три")
	}
	steps, err := strconv.Atoi(split[0])
	if err != nil {
		return fmt.Errorf("ошибка: преобразования первого элемента в int")
	}
	if steps <= 0 {
		return fmt.Errorf("ошибка: количетсво шагов должно быть положительным")
	}
	t.Steps = steps
	t.TrainingType = split[1]
	parseTime, err := time.ParseDuration(strings.TrimSpace(split[2]))
	if err != nil {
		return fmt.Errorf("ошибка: преобразования времени")
	}
	if parseTime <= 0 {
		return fmt.Errorf("ошибка: продолжительность должна быть положительной")
	}
	t.Duration = parseTime
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(t.Steps, t.Height)
	mSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var calories float64
	var err error
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("ошибка: неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}
	print := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, mSpeed, calories)
	return print, nil
}
