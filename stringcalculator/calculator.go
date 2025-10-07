package stringcalculator

import "strconv"

func Add(numbers string) (int, error) {
	if len(numbers) == 0 {
		return 0, nil
	}
	return strconv.Atoi(numbers)
}
