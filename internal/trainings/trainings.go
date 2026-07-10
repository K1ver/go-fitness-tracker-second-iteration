package trainings

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

var (
	// ErrIncorrectTrainingType ошибка типа тренировки
	ErrIncorrectTrainingType = errors.New("неизвестный тип тренировки")

	// ErrInvalidParse ошибка при преобразовании
	ErrInvalidParse = errors.New("wrong argument for parsing")
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse метод для парсинга данных в структуру Training
func (t *Training) Parse(data string) (err error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return errors.New("wrong count of arguments")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidParse, err)
	}
	if steps <= 0 {
		return fmt.Errorf("%w: steps must be greater than zero", spentenergy.ErrWrongArgument)
	}

	trainingType := parts[1]

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidParse, err)
	}
	if duration <= time.Duration(0) {
		return fmt.Errorf("%w: duration must be greater than zero", spentenergy.ErrWrongArgument)
	}

	t.Steps = steps
	t.TrainingType = trainingType
	t.Duration = duration
	return nil
}

// ActionInfo расчет данных и преобразование их в строку
func (t *Training) ActionInfo() (string, error) {
	var spentCalories float64
	var err error

	distanceKM := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	durationHours := t.Duration.Hours()

	switch t.TrainingType {
	case "Ходьба":
		spentCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Бег":
		spentCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", ErrIncorrectTrainingType
	}
	if err != nil {
		log.Println(err)
		return "", err
	}
	return fmt.Sprintf("Тип тренировки: %s\n"+
		"Длительность: %.2f ч.\n"+
		"Дистанция: %.2f км.\n"+
		"Скорость: %.2f км/ч\n"+
		"Сожгли калорий: %.2f\n", t.TrainingType, durationHours, distanceKM, meanSpeed, spentCalories), nil
}
