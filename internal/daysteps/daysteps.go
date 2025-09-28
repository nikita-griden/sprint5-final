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

	daySplitData := strings.Split(datastring, ",")
	if len(daySplitData) != 2 {
		return errors.New("daySplitData != 2")
	}
	daySteps, err := strconv.Atoi(daySplitData[0])
	if err != nil {
		return err
	}
	if daySteps <= 0 {
		return errors.New("daysteps <=0 ")
	}
	ds.Steps = daySteps
	durationInDay, err := time.ParseDuration(daySplitData[1])
	if err != nil {
		return err
	}
	if durationInDay <= 0 {
		return errors.New("durationInDay <= 0")
	}
	ds.Duration = durationInDay
	return nil

}

func (ds DaySteps) ActionInfo() (string, error) {
	actionDistance := spentenergy.Distance(ds.Steps, ds.Height)
	actionBurnedCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(`Количество шагов: %d.
Дистанция составила %0.2f км.
Вы сожгли %0.2f ккал.
`, ds.Steps, actionDistance, actionBurnedCalories), nil

}
