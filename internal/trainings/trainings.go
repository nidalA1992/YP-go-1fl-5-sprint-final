package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

var ErrInvalidData = errors.New("invalid data")
var ErrZeroOrNegativeValue = errors.New("zero or negative value")
var ErrUnknownTrainingType = errors.New("неизвестный тип тренировки")

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	data := strings.Split(datastring, ",")
	if len(data) != 3 {
		return fmt.Errorf("parse error: datastring: %s: %w", datastring, ErrInvalidData)
	}

	steps, err := strconv.Atoi(data[0])
	if err != nil {
		return fmt.Errorf("parse error: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("parse steps error: %w", ErrZeroOrNegativeValue)
	}

	duration, err := time.ParseDuration(data[1])
	if err != nil {
		return fmt.Errorf("parse error: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("parse duration error: %w", ErrZeroOrNegativeValue)
	}

	t.Steps = steps
	t.TrainingType = data[1]
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	var calories float64
	switch t.TrainingType {
	case "Бег":
		c, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("action info error: %w", err)
		}
		calories = c
	case "Ходьба":
		c, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("action info error: %w", err)
		}
		calories = c
	default:
		return "", fmt.Errorf("action info error: %w", ErrUnknownTrainingType)
	}

	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	result := fmt.Sprintf(`Тип тренировки: %s
								  Длительность: %.2f ч.
								  Дистанция: %.2f км.
								  Скорость: %.2f км/ч
								  Сожгли калорий: %.2f 
	`, t.TrainingType, t.Duration, distance, speed, calories,
	)
	return result, nil
}
