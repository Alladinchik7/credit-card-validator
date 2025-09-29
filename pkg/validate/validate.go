package validLuhn

import (
	"strconv"
	"strings"
)

func ValidateLuhn(number string) bool {
	// Очищаем номер от пробелов и нецифровых символов
	cleaned := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, number)

	if len(cleaned) < 2 {
		return false
	}

	sum := 0
	isSecond := false

	// Проходим по цифрам справа налево
	for i := len(cleaned) - 1; i >= 0; i-- {
		digit, err := strconv.Atoi(string(cleaned[i]))
		if err != nil {
			return false
		}

		if isSecond {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
		isSecond = !isSecond
	}

	return sum%10 == 0
}
