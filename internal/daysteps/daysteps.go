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

var ErrParse = errors.New("daysteps parse error")
var ErrActionInfo = errors.New("daysteps action info error")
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
		return fmt.Errorf("%w: %w: datastring: %s", ErrParse, ErrInvalidData, datastring)
	}

	steps, err := strconv.Atoi(data[0])
	if err != nil {
		return fmt.Errorf("%w: %w", ErrParse, err)
	}
	if steps <= 0 {
		return fmt.Errorf("%w: %w: steps: %d", ErrParse, ErrZeroOrNegativeValue, steps)
	}

	duration, err := time.ParseDuration(data[1])
	if err != nil {
		return fmt.Errorf("%w: %w", ErrParse, err)
	}
	if duration <= 0 {
		return fmt.Errorf("%w: %w: duration", ErrParse, ErrZeroOrNegativeValue)
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrActionInfo, err)
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)
	return result, nil
}
