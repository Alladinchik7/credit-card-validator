package validate

import (
	"fmt"
	"unicode"
)

func ValidateInput(cardNumber string) error {
	count := 0
	
	for _, v := range cardNumber {
		if v != ' ' {
			if unicode.IsDigit(v) {
				count++
			}else {
				return fmt.Errorf("invalid input card number")
			}
		}
	} 

	if count < 13 || count > 19 {
		return fmt.Errorf("invalid input card number")
	}

	return nil
}