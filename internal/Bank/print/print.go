package printBank

import (
	bank "credit-card-validator/internal/Bank"

	"github.com/cheynewallace/tabby"
)

func PrintBank(banks []bank.Bank) {
	t := tabby.New()
	t.AddHeader("Name", "BinForm", "BinTo")
	for _, b := range banks {
		t.AddLine(b.Name, b.BinForm, b.BinTo)
	}
	t.Print()
}