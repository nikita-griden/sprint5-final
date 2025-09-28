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

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	dataSlices := strings.Split(datastring, ",")
	if len(dataSlices) != 3 {
		return errors.New("длина слайса не равна 3")
	}
	stepsData, err := strconv.Atoi(dataSlices[0])
	if err != nil {
		return err
	}
	if stepsData <= 0 {
		return errors.New("steps data <=0")
	}
	t.Steps = stepsData
	t.TrainingType = string(dataSlices[1])
	durationData, err := time.ParseDuration(dataSlices[2])
	if err != nil {
		return err
	}
	if durationData <= 0 {
		return errors.New("durationData <= 0")
	}
	t.Duration = durationData
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distanceForInfo := spentenergy.Distance(t.Steps, t.Height)
	avgSpeedForInfo := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if t.TrainingType == "Ходьба" {
		walkCalories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %0.2f км.
Скорость: %0.2f км/ч
Сожгли калорий: %0.2f
`, t.TrainingType, t.Duration.Hours(), distanceForInfo, avgSpeedForInfo, walkCalories), nil

	} else if t.TrainingType == "Бег" {
		runCalories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %0.2f км.
Скорость: %0.2f км/ч
Сожгли калорий: %0.2f
`, t.TrainingType, t.Duration.Hours(), distanceForInfo, avgSpeedForInfo, runCalories), nil

	} else {
		return "", errors.New("неизвестный тип тренировки")
	}
}
