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
var ErrParse = errors.New("trainings parse error")
var ErrActionInfo = errors.New("trainings action info error")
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
		return fmt.Errorf("%w: %w: datastring: %s", ErrParse, ErrInvalidData, datastring)
	}

	steps, err := strconv.Atoi(data[0])
	if err != nil {
		return fmt.Errorf("%w: %w", ErrParse, err)
	}
	if steps <= 0 {
		return fmt.Errorf("%w: %w: steps: %d", ErrParse, ErrZeroOrNegativeValue, steps)
	}

	duration, err := time.ParseDuration(data[2])
	if err != nil {
		return fmt.Errorf("%w: %w", ErrParse, err)
	}
	if duration <= 0 {
		return fmt.Errorf("%w: %w: duration", ErrParse, ErrZeroOrNegativeValue)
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
			return "", fmt.Errorf("%w: %w", ErrActionInfo, err)
		}
		calories = c
	case "Ходьба":
		c, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("%w: %w", ErrActionInfo, err)
		}
		calories = c
	default:
		return "", fmt.Errorf("%w: %w", ErrActionInfo, ErrUnknownTrainingType)
	}

	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, speed, calories)
	return result, nil
}
