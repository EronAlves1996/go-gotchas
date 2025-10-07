package stringcalculator

import (
	"regexp"
	"strconv"
)

func Add(numbers string) (int, error) {
	if len(numbers) == 0 {
		return 0, nil
	}
	rg := regexp.MustCompile("[,|\n]")
	splited := rg.Split(numbers, -1)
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
