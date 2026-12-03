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
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {

	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return errors.New("expected 2 fields")
	}

	ds.Steps, err = strconv.Atoi(parts[0])
	if err != nil {
		return err
	}

	if ds.Steps <= 0{
		return errors.New("steps must be positive")
	}

	ds.Duration, err = time.ParseDuration(parts[1])
	if err != nil {
		return err
	}

	if ds.Duration <= 0{
		return errors.New("Duration must be positive")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distanceKm := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distanceKm, calories), nil
}
