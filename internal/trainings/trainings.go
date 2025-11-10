package trainings

import (
	"strconv"
	"fmt"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	personaldata.Personal
	Steps int
	TrainingType string
	Duration time.Duration
}

func (t *Training) Parse(datastring string) (err error) {
	slice := strings.Split(datastring, ",")
	if len(slice) != 3 {
		return fmt.Errorf("not valid number of input parameters")
	}

	steps, err := strconv.ParseInt(slice[0], 10, 0)
	if err != nil {
		return err
	}
	if steps <= 0 {
		return fmt.Errorf("number of steps is less or equal than 0")
	}

	t.Steps = int(steps)
	t.TrainingType = slice[1]

	duration, err := time.ParseDuration(slice[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return fmt.Errorf("duration is less or equal than 0")
	}

	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var spentCalories float64
	var err error
	if t.TrainingType == "Ходьба" {
		spentCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	} else if t.TrainingType == "Бег" {
		spentCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	} else {
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, spentCalories), nil
}
