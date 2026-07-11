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

// ErrInvalidParse ошибка при преобразовании
var ErrInvalidParse = errors.New("wrong argument for parsing")

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(data string) (err error) {
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return errors.New("wrong count of arguments")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidParse, err)
	}
	if steps <= 0 {
		return fmt.Errorf("%w: steps must be greater than zero", spentenergy.ErrWrongArgument)
	}

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidParse, err)
	}
	if duration <= time.Duration(0) {
		return fmt.Errorf("%w: duration must be greater than zero", spentenergy.ErrWrongArgument)
	}

	ds.Steps = steps
	ds.Duration = duration
	return nil
}

func (ds *DaySteps) ActionInfo() (string, error) {
	distanceKm := spentenergy.Distance(ds.Steps, ds.Height)

	cal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\n"+
		"Дистанция составила %.2f км.\n"+
		"Вы сожгли %.2f ккал.\n", ds.Steps, distanceKm, cal), nil
}
