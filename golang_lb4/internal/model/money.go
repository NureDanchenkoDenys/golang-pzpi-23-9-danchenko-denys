package model

import (
	"fmt"
	"strconv"
	"strings"
)

type Money int64

const MaxMoney Money = 9_999_999_999

func ParseMoney(raw string) (Money, error) {
	whole, fraction, dot := strings.Cut(raw, ".")
	if !digits(whole) || len(fraction) > 2 || (dot && !digits(fraction)) {
		return 0, Invalid("введіть суму з точністю до двох знаків після крапки")
	}
	hryvnias, err := strconv.ParseUint(whole, 10, 64)
	if err != nil || hryvnias > uint64(MaxMoney/100) {
		return 0, Invalid("сума перевищує допустиму межу")
	}
	kopecks := Money(0)
	if dot {
		kopecks = Money(fraction[0]-'0') * 10
		if len(fraction) == 2 {
			kopecks += Money(fraction[1] - '0')
		}
	}
	return Money(hryvnias)*100 + kopecks, nil
}

func digits(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func (m Money) String() string {
	if m < 0 {
		return fmt.Sprintf("-%d.%02d", -(m / 100), -(m % 100))
	}
	return fmt.Sprintf("%d.%02d", m/100, m%100)
}

func (m *Money) Scan(value any) error {
	var s string
	switch v := value.(type) {
	case []byte:
		s = string(v)
	case string:
		s = v
	default:
		return fmt.Errorf("очікувалося десяткове значення, отримано %T", value)
	}
	n, err := ParseMoney(s)
	if err != nil {
		return err
	}
	*m = n
	return nil
}
