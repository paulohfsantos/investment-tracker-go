package domain

import "time"

// Quote representa uma cotação de ativo em determinado momento
type Quote struct {
	ID        int64     `json:"id" db:"id"`
	AssetID   int64     `json:"asset_id" db:"asset_id"`     // FK para assets
	Ticker    string    `json:"ticker" db:"ticker"`         // Ex: PETR4
	Price     float64   `json:"price" db:"price"`           // Preço atual
	Change    float64   `json:"change" db:"change"`         // Variação em %
	Volume    int64     `json:"volume" db:"volume"`         // Volume negociado
	MarketCap float64   `json:"market_cap" db:"market_cap"` // Valor de mercado
	High      float64   `json:"high" db:"high"`             // Máxima do dia
	Low       float64   `json:"low" db:"low"`               // Mínima do dia
	Open      float64   `json:"open" db:"open"`             // Abertura
	Close     float64   `json:"close" db:"close"`           // Fechamento anterior
	Source    string    `json:"source" db:"source"`         // brapi, hgbrasil, bcb
	FetchedAt time.Time `json:"fetched_at" db:"fetched_at"` // Quando foi buscado da API
	QuotedAt  time.Time `json:"quoted_at" db:"quoted_at"`   // Data/hora real da cotação
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// IsValid valida se a cotação tem dados mínimos
func (q *Quote) IsValid() bool {
	return q.Ticker != "" && q.Price > 0 && !q.QuotedAt.IsZero()
}

// CalculateChange calcula a variação percentual
// Change = ((Price - Close) / Close) * 100
func (q *Quote) CalculateChange() {
	if q.Close > 0 {
		q.Change = ((q.Price - q.Close) / q.Close) * 100
	}
}

// IsRecent verifica se a cotação é recente (menos de 15 minutos)
func (q *Quote) IsRecent() bool {
	return time.Since(q.FetchedAt) < 15*time.Minute
}

// DayRange retorna a amplitude do dia (high - low)
func (q *Quote) DayRange() float64 {
	if q.High > 0 && q.Low > 0 {
		return q.High - q.Low
	}
	return 0
}

// DayRangePercent retorna a amplitude do dia em %
func (q *Quote) DayRangePercent() float64 {
	if q.Low > 0 {
		return (q.DayRange() / q.Low) * 100
	}
	return 0
}
