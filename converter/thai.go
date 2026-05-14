package converter

import (
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

var (
	thaiDigits    = []string{"", "หนึ่ง", "สอง", "สาม", "สี่", "ห้า", "หก", "เจ็ด", "แปด", "เก้า"}
	thaiPositions = []string{"", "สิบ", "ร้อย", "พัน", "หมื่น", "แสน"}
)

// convertBelowMillion converts an integer in the range [1, 999999] to Thai words.
// Applies Thai-specific rules: "สิบ" not "หนึ่งสิบ", "ยี่สิบ" not "สองสิบ", "เอ็ด" not "หนึ่ง" at the ones place.
func convertBelowMillion(n uint64) string {
	var result strings.Builder
	divisor := uint64(100_000)
	for i := 5; i >= 0; i-- {
		d := int(n / divisor % 10)
		if d != 0 {
			digit := thaiDigits[d]
			switch {
			case i == 1 && d == 1:
				digit = "" // "สิบ" not "หนึ่งสิบ"
			case i == 1 && d == 2:
				digit = "ยี่" // "ยี่สิบ" not "สองสิบ"
			case i == 0 && d == 1 && n >= 10:
				digit = "เอ็ด" // "เอ็ด" not "หนึ่ง" at ones when multi-digit
			}
			result.WriteString(digit + thaiPositions[i])
		}
		divisor /= 10
	}

	return result.String()
}

// intToThai converts any non-negative integer to Thai words.
// Handles numbers ≥ 1,000,000 by recursively grouping into millions ("ล้าน").
func intToThai(n uint64) string {
	if n == 0 {
		return "ศูนย์"
	}
	if n < 1_000_000 {
		return convertBelowMillion(n)
	}
	result := intToThai(n/1_000_000) + "ล้าน"
	if rem := n % 1_000_000; rem > 0 {
		result += convertBelowMillion(rem)
	}
	return result
}

// ToThaiText converts a decimal amount to Thai baht/satang text (e.g. "ยี่สิบเอ็ดบาทเจ็ดสิบห้าสตางค์").
// Returns an error if d is negative.
func ToThaiText(d decimal.Decimal) (string, error) {
	if d.IsNegative() {
		return "", fmt.Errorf("value must be greater than or equal 0")
	}

	baht := d.Floor()
	satang := d.Sub(baht).Mul(decimal.NewFromInt(100)).Round(0).BigInt().Uint64()

	result := intToThai(baht.BigInt().Uint64()) + "บาท"
	if satang == 0 {
		return result + "ถ้วน", nil
	}
	return result + intToThai(satang) + "สตางค์", nil
}
