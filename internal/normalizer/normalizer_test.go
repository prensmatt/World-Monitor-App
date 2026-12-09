package normalizer

import(
	"testing"

	"go-ingestor/internal/provider"
)

func TestNormalize_Success(t *testing.T){
	rawRates := []provider.RawRate{
		{
			Date: "2026-12-07",
			Base: "USD",
			Quote: "EUR",
			Rate: 0.85,
		},
	}
	nRates, err := Normalize(rawRates)
	if err != nil{
		t.Fatalf("expected no error, got %v", err)
	}
	if len(nRates) != 1{
		t.Fatalf("expected 1 normalized rate, got %d", len(nRates))
	}
	
}

func TestNormalize_InvalidDate(t *testing.T){

}

func TestNormalize_InvalidCurrency(t *testing.T){

}

func TestNormalize_SameCurrency(t *testing.T){

}

func TestNormalize_InvalidRate(t *testing.T){

}
