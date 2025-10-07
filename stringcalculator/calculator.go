package stringcalculator

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
)

func Add(numbers string) (int, error) {
	if len(numbers) == 0 {
		return 0, nil
	}
	delimiter := ","
	parseableString := numbers
	if numbers[0] == '/' && numbers[1] == '/' {
		delimiter = string(numbers[2])
		parseableString = numbers[4:]
	}
	rg := regexp.MustCompile(fmt.Sprintf("[%s|\n]", delimiter))
	splited := rg.Split(parseableString, -1)
	result := 0
	for _, v := range splited {
		r, err := strconv.Atoi(v)
		if err != nil {
			return 0, err
		}
		if r < 0 {
			return 0, errors.New("negatives not allowed")
		}
		result += r
	}
	return result, nil
}
