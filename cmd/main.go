package main

import (
	bank "credit-card-validator/internal/Bank"
	"credit-card-validator/internal/Bank/identify"
	usrinput "credit-card-validator/internal/Input/userinput"
	"credit-card-validator/internal/Input/validate"
	"credit-card-validator/pkg/database/opendb"
	validLuhn "credit-card-validator/pkg/validate"
	"fmt"
	"log"
)

func main() {
	if err := opendb.Init(); err != nil {
		log.Fatal("❌ Database initialization failed: ", err)
	}
	log.Println("Database initialization ✅")

	dbHand := &bank.DBHandler{DB: *opendb.DB}
	
	var banks []bank.Bank
	err := dbHand.ReadBank(&banks)
	if err != nil {
		log.Fatal("❌", err)
	}
	log.Println("Banks are loaded ✅")

	for {
		cardNumber, err := usrinput.GetUserInput()
		if err != nil {
			log.Fatal(err)
		}

		if cardNumber == "" {
			fmt.Println("Programm end")
			return
		}

		log.Println("\nStarted validations input number card ...")
		if err := validate.ValidateInput(cardNumber); err != nil {
			fmt.Println("❌ ", err)
			continue
		}
		fmt.Println("✅ Input number card validate")

		log.Println("\nStarted validations number card ...")
		if !validLuhn.ValidateLuhn(cardNumber) {
			fmt.Println("❌ invalid card number")
			continue
		}
		fmt.Println("✅ Number card validate")

		log.Println("\nGetting a bin...")
		bin, err := identify.ExtractBIN(cardNumber)
		if err != nil {
			fmt.Println("❌ ", err)
			continue
		}
		fmt.Println("✅ The bin has been received")

		log.Println("\nStarted identify your bank...")
		bankName, err := identify.IdentifyBank(bin, dbHand)
		if err != nil {
			fmt.Println("❌ ", err)
			continue
		}
		fmt.Println("Bank: ", bankName)
	}
}