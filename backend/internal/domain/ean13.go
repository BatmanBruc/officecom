package domain

// IsValidEAN13WithPrefix проверяет EAN-13 и обязательный префикс.
func IsValidEAN13WithPrefix(barcode, prefix string) bool {
	if len(prefix) > len(barcode) || barcode[:len(prefix)] != prefix {
		return false
	}
	return IsValidEAN13(barcode)
}

// IsValidEAN13 проверяет длину, цифры и контрольную сумму EAN-13.
func IsValidEAN13(barcode string) bool {
	if len(barcode) != 13 {
		return false
	}

	sum := 0
	for index := 0; index < 12; index++ {
		digit := barcode[index]
		if digit < '0' || digit > '9' {
			return false
		}
		value := int(digit - '0')
		if index%2 == 0 {
			sum += value
		} else {
			sum += 3 * value
		}
	}

	checkDigit := (10 - sum%10) % 10
	last := barcode[12]
	if last < '0' || last > '9' {
		return false
	}
	return int(last-'0') == checkDigit
}
