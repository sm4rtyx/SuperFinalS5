package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	personaldata.Personal
	Steps    int
	Duration time.Duration
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	split := strings.Split(datastring, ",")
	if len(split) != 2 {
		return fmt.Errorf("ошибка: входящих переменных не два")
	}
	steps, err := strconv.Atoi(split[0])
	if err != nil {
		return fmt.Errorf("ошибка: преобразования первого элемента в int")
	}
	if steps <= 0 {
		return fmt.Errorf("ошибка: количетсво шагов должно быть положительным")
	}
	ds.Steps = steps
	parseTime, err := time.ParseDuration(strings.TrimSpace(split[1]))
	if err != nil {
		return fmt.Errorf("ошибка: преобразования времени")
	}
	if parseTime <= 0 {
		return fmt.Errorf("ошибка: продолжительность должна быть положительной")
	}
	ds.Duration = parseTime
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	if ds.Steps <= 0 {
		return "", fmt.Errorf("ошибка: количество шагов должно быть положительным")
	}
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	print := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)
	return print, nil
}
