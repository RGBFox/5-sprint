package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/RGBFox/5-sprint/internal/personaldata"
	"github.com/RGBFox/5-sprint/internal/spentenergy"
)

type DaySteps struct {
	Steps                 int           //  — количество шагов.
	Duration              time.Duration // — длительность прогулки.
	personaldata.Personal               // — встроенная структура Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	s := strings.Split(datastring, ",")
	if len(s) != 2 {
		return fmt.Errorf("неверное количество элементов: ожидалось 2, получено %d", len(s))
	}
	step, err := strconv.Atoi(s[0])
	if err != nil {
		return err
	}
	dur, err := time.ParseDuration(s[1])
	if err != nil {
		return err
	}
	if step <= 0 || dur <= 0 {
		return fmt.Errorf("шаги и длительность должны быть положительными")
	}
	ds.Steps = step
	ds.Duration = dur
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	dis := spentenergy.Distance(ds.Steps, ds.Height)
	if dis <= 0 {
		return "", fmt.Errorf("некоректные данные")
	}
	speed := spentenergy.MeanSpeed(ds.Steps, ds.Height, ds.Duration)
	if speed <= 0 {
		return "", fmt.Errorf("некоректные данные")
	}
	var kkal float64
	var err error
	kkal, err = spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(`Количество шагов: %d.
Дистанция составила %.2f км.
Вы сожгли %.2f ккал.
`, ds.Steps, dis, kkal), nil

}
