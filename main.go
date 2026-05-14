package main

import (
	"fmt"

	"decimal-to-thai-text/converter"

	"github.com/shopspring/decimal"
)

func main() {
	inputs := []decimal.Decimal{
		decimal.NewFromFloat(0),          // ศูนย์บาทถ้วน
		decimal.NewFromFloat(1),          // ones only — no เอ็ด without tens
		decimal.NewFromFloat(10),         // tens=1: "สิบ" not "หนึ่งสิบ"
		decimal.NewFromFloat(11),         // tens=1 + ones=1: เอ็ด rule
		decimal.NewFromFloat(20),         // tens=2: ยี่ rule
		decimal.NewFromFloat(21),         // tens=2 + ones=1: ยี่ + เอ็ด
		decimal.NewFromFloat(101),        // hundreds + ones=1: เอ็ด with higher place
		decimal.NewFromFloat(999999),     // all six positions below million
		decimal.NewFromFloat(1_000_000),  // million boundary
		decimal.NewFromFloat(1_000_715),  // million + sub-million remainder
		decimal.NewFromFloat(1000000000), // multiple millions
		decimal.NewFromFloat(0.11),       // satang: tens=1 + ones=1 → สิบเอ็ดสตางค์
		decimal.NewFromFloat(0.21),       // satang: tens=2 + ones=1 → ยี่สิบเอ็ดสตางค์
		decimal.NewFromFloat(33333.75),   // baht + satang combined
		decimal.NewFromFloat(-1),         // negative: error case
	}
	for _, input := range inputs {
		fmt.Println(input)
		result, err := converter.ToThaiText(input)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(result)
		fmt.Println("========================")
	}
}
