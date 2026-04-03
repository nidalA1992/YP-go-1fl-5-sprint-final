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

var ErrInvalidData = errors.New("invalid data")
var ErrZeroOrNegativeValue = errors.New("zero or negative value")

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	data := strings.Split(datastring, ",")
	if len(data) != 2 {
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

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("action info error: %w", err)
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)

	result := fmt.Sprintf(`Количество шагов: %d.
								  Дистанция составила %.2f км.
								  Вы сожгли %.2f ккал.
	`, ds.Steps, distance, calories,
	)
	return result, nil
}
