package mathx

import "errors"

func Sum(a, b int) int { return a + b }

func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("divide by zero")
	}
	return a / b, nil
}

// MustDivide возвращает результат деления или паникует при делении на ноль.
// Используется для демонстрации проверки паники в тестах.
func MustDivide(a, b int) int {
	res, err := Divide(a, b)
	if err != nil {
		panic(err.Error())
	}
	return res
}
