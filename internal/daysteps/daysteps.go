package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("invalid data format: expected 2 fields, got %d", len(parts))
	}
	steps, err := strconv.Atoi(parts[0])

	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("steps count must be greater than zero")
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("time must be greater than zero")
	}
	ds.Duration = duration

	return nil

}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	dist := spentenergy.Distance(ds.Steps, ds.Height)
	info := fmt.Sprintf(`Количество шагов: %d.
Дистанция составила %.2f км.
Вы сожгли %.2f ккал.
`, ds.Steps, dist, calories)
	return info, nil

}
