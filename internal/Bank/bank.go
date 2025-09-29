package bank

import (
	"fmt"
	"log"

	"gorm.io/gorm"
)

type DBHandler struct {
	DB gorm.DB
}

type Bank struct {
	Name    string `json:"name" gorm:"column:name;type:text"`
	BinForm int    `json:"binform" gorm:"column:bin_form;type:int"`
	BinTo   int    `json:"binto" gorm:"column:bin_to;type:int"`
}

func (db *DBHandler) InsertBank(bank *Bank) error {
	result := db.DB.Create(&bank)
	if result.Error != nil {
		return fmt.Errorf("error creating bank: %v", result.Error)
	}
	log.Println("Bank created")
	return nil
}

func (db *DBHandler) ReadBank(banks *[]Bank) error {
	res := db.DB.Find(&banks)
	if res.Error != nil {
		return fmt.Errorf("failed reading banks from DataBase: %v", res.Error)
	}

	return nil
}
