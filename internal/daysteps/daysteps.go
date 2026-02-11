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
	dataSlice := strings.Split(datastring, ",")
	if len(dataSlice) != 2 {
		return errors.New("неверный формат")
	}

	step, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return err
	}

	duration, err := time.ParseDuration(dataSlice[1])
	if err != nil {
		return err
	}

	if duration <= 0 {
		return errors.New("Время должно быть больше нуля")
	}

	if step <= 0 {
		return errors.New("Количество шагов должно быть больше нуля")
	}

	ds.Steps = step

	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, spentenergy.Distance(ds.Steps, ds.Personal.Height), calories), nil

}
