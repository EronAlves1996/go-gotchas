package stringcalculator

import (
	"strconv"
	"strings"
)

func Add(numbers string) (int, error) {
	if len(numbers) == 0 {
		return 0, nil
	}
	splited := strings.Split(numbers, ",")
	result := 0
	for _, v := range splited {
		r, err := strconv.Atoi(v)
		if err != nil {
			return 0, err
		}
		result += r
	}
	return result, nil
}
