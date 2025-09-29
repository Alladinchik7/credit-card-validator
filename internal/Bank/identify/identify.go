package identify

import (
	bank "credit-card-validator/internal/Bank"
	"credit-card-validator/pkg/validate"
	"fmt"
	"strconv"
)

func IdentifyBank(bin int, db *bank.DBHandler) (string, error) {
	flag := false
	var banks []bank.Bank
	var bank string
	db.ReadBank(&banks)

	for _, v := range banks {
		if bin >= v.BinForm && bin <= v.BinTo {
			flag = true
			bank = v.Name
		}
	}

	if !flag {
		return "", fmt.Errorf("unknown bank")
	}

	return bank, nil
}

func ExtractBIN(numberStr string) (int, error) {
	if !validLuhn.ValidateLuhn(numberStr) {
		return 0, fmt.Errorf("invalid card number")
	}

	numberCard, err := strconv.Atoi(numberStr[:6])
	if err != nil {
		return 0, err
	}
	return numberCard, nil
}