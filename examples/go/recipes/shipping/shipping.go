package shipping

import "fmt"

type Rates interface {
	PerKilo(country string) int
}

// Quote returns the shipping price in cents. Orders of 20 kg or more get 10% off.
func Quote(rates Rates, country string, kilos int) (int, error) {
	if kilos <= 0 {
		return 0, fmt.Errorf("weight must be positive, got %d", kilos)
	}
	price := rates.PerKilo(country) * kilos
	if kilos >= 20 {
		price = price * 9 / 10
	}
	return price, nil
}
