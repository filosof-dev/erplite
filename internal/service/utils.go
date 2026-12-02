package service

import (
	"strconv"
)

// generateNext генерирует номер заказа.
func (s *OrderService) generateNext(lastNum string) (string, error) {
	var newNum string

	rNum := []rune(lastNum)

	prefix := string(rNum[:1])
	numPart := string(rNum[1:])

	n, err := strconv.Atoi(numPart)
	if err != nil {
		return "", err
	}

	n++
	newNum = prefix + strconv.Itoa(n)

	return newNum, nil
}
