package brapi

import "time"

// QuoteResponse é a resposta da API da brapi para cotações
type QuoteResponse struct {
	Results []QuoteResult `json:"results"`
}

// QuoteResult representa uma cotação individual
type QuoteResult struct {
	Symbol                     string    `json:"symbol"`                     // PETR4
	ShortName                  string    `json:"shortName"`                  // Petrobras PN
	LongName                   string    `json:"longName"`                   // Petróleo Brasileiro S.A. - Petrobras
	Currency                   string    `json:"currency"`                   // BRL
	RegularMarketPrice         float64   `json:"regularMarketPrice"`         // Preço atual
	RegularMarketChange        float64   `json:"regularMarketChange"`        // Variação R$
	RegularMarketChangePercent float64   `json:"regularMarketChangePercent"` // Variação %
	RegularMarketTime          time.Time `json:"regularMarketTime"`          // Timestamp
	RegularMarketDayHigh       float64   `json:"regularMarketDayHigh"`       // Máxima
	RegularMarketDayLow        float64   `json:"regularMarketDayLow"`        // Mínima
	RegularMarketVolume        int64     `json:"regularMarketVolume"`        // Volume
	RegularMarketPreviousClose float64   `json:"regularMarketPreviousClose"` // Fechamento anterior
	RegularMarketOpen          float64   `json:"regularMarketOpen"`          // Abertura
	MarketCap                  float64   `json:"marketCap"`                  // Valor de mercado
	AverageDailyVolume10Day    int64     `json:"averageDailyVolume10Day"`    // Volume médio 10 dias
	FiftyTwoWeekLow            float64   `json:"fiftyTwoWeekLow"`            // Mínima 52 semanas
	FiftyTwoWeekHigh           float64   `json:"fiftyTwoWeekHigh"`           // Máxima 52 semanas
	TwoHundredDayAverage       float64   `json:"twoHundredDayAverage"`       // Média 200 dias
	LogoURL                    string    `json:"logourl"`                    // Logo da empresa
}

// DividendsResponse é a resposta da API para dividendos
type DividendsResponse struct {
	Results []DividendsResult `json:"results"`
}

// DividendsResult representa dividendos de um ativo
type DividendsResult struct {
	Symbol        string    `json:"symbol"`
	DividendsData Dividends `json:"dividendsData"`
}

// Dividends contém o histórico de dividendos
type Dividends struct {
	CashDividends []CashDividend `json:"cashDividends"`
}

// CashDividend representa um dividendo individual
type CashDividend struct {
	AssetIssued   string  `json:"assetIssued"`   // PETR4
	PaymentDate   string  `json:"paymentDate"`   // 2024-12-15
	Rate          float64 `json:"rate"`          // 0.50
	RelatedTo     string  `json:"relatedTo"`     // Período referente
	ApprovedOn    string  `json:"approvedOn"`    // Data aprovação
	IsinCode      string  `json:"isinCode"`      // ISIN
	Label         string  `json:"label"`         // Descrição
	LastDatePrior string  `json:"lastDatePrior"` // Última data COM
	Remarks       string  `json:"remarks"`       // Observações
}

// ErrorResponse representa um erro da API
type ErrorResponse struct {
	Message string `json:"message"`
	Error   string `json:"error"`
}
