package frankfurter

type CurrencyResponse struct {
    ISOCode    string `json:"iso_code"`
    ISONumeric string `json:"iso_numeric"`
    Name       string `json:"name"`
    Symbol     string `json:"symbol"`
    Type       string `json:"type"`
}
