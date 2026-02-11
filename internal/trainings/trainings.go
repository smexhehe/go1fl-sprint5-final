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

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(dataString string) (err error) {
	dataSlice := strings.Split(dataString, ",")
	if len(dataSlice) != 3 {
		return errors.New("неверный формат")
	}

	step, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return err
	}

	if step <= 0 {
		return errors.New("количество шагов должно быть больше 0")
	}

	duration, err := time.ParseDuration(dataSlice[2])
	if err != nil {
		return err
	}

	if duration <= 0 {
		return errors.New("время должно быть больше нуля")
	}

	t.Steps = step

	t.TrainingType = dataSlice[1]

	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	switch t.TrainingType {
	case "Бег":
		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
		return fmt.Sprintf(
			"Тип тренировки: Бег\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.Duration.Hours(), distance, meanSpeed, calories), nil
	case "Ходьба":
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
		return fmt.Sprintf(
			"Тип тренировки: Ходьба\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.Duration.Hours(), distance, meanSpeed, calories), nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}
