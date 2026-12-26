package shipping

import (
	"slices"
	"testing"
)

type fakeRates struct {
	asked []string
}

func (f *fakeRates) PerKilo(country string) int {
	f.asked = append(f.asked, country)
	return 100
}

func TestQuote(t *testing.T) {
	tests := []struct {
		name  string
		kilos int
		want  int
	}{
		{"one kilo", 1, 100},
		{"just under the discount", 19, 1900},
		{"discount starts", 20, 1800},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Quote(&fakeRates{}, "PT", tt.kilos)
			if err != nil {
				t.Fatal(err) // stops this test
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want) // carries on
			}
		})
	}
}

func TestQuoteAsksForTheRightCountry(t *testing.T) {
	rates := &fakeRates{}
	if _, err := Quote(rates, "PT", 1); err != nil {
		t.Fatal(err)
	}
	if want := []string{"PT"}; !slices.Equal(rates.asked, want) {
		t.Errorf("asked for %v, want %v", rates.asked, want)
	}
}

func TestQuoteRejectsAWeightOfZero(t *testing.T) {
	if _, err := Quote(&fakeRates{}, "PT", 0); err == nil {
		t.Error("want an error")
	}
}
