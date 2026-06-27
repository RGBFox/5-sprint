package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/RGBFox/5-sprint/internal/personaldata"
	"github.com/RGBFox/5-sprint/internal/spentenergy"
)

type Training struct {
	Steps                 int           // количество шагов, проделанных за тренировку.
	TrainingType          string        // тип тренировки(бег или ходьба).
	Duration              time.Duration // длительность тренировки.
	personaldata.Personal               // встроенная структура Personal
}

func (t *Training) Parse(datastring string) (err error) {
	s := strings.Split(datastring, ",")
	if len(s) != 3 {
		return fmt.Errorf("неверное количество элементов: ожидалось 3, получено %d", len(s))
	}
	step, err := strconv.Atoi(s[0])
	if err != nil {
		return err
	}

	dur, err := time.ParseDuration(s[2])
	if err != nil {
		return err
	}
	if step <= 0 || dur <= 0 {
		return fmt.Errorf("шаги и длительность должны быть положительными")
	}
	t.Steps = step
	t.TrainingType = s[1]
	t.Duration = dur
	return nil
}

func (t Training) ActionInfo() (string, error) {
	dis := spentenergy.Distance(t.Steps, t.Height)
	if dis <= 0 {
		return "", fmt.Errorf("некоректные данные")
	}
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if speed <= 0 {
		return "", fmt.Errorf("некоректные данные")
	}
	var kkal float64
	var err error
	switch t.TrainingType {
	case "Бег":
		kkal, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	case "Ходьба":
		kkal, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	return fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, t.TrainingType, t.Duration.Hours(), dis, speed, kkal), nil
}
