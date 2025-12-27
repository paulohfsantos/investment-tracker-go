package domain

import "time"

// IPCAHistory representa o histórico mensal do IPCA
type IPCAHistory struct {
	ID              int64     `json:"id" db:"id"`
	Year            int       `json:"year" db:"year"`
	Month           int       `json:"month" db:"month"`
	Rate            float64   `json:"rate" db:"rate"`                         // Taxa mensal (ex: 0.56 = 0.56%)
	AccumulatedYear float64   `json:"accumulated_year" db:"accumulated_year"` // Acumulado no ano
	Accumulated12M  float64   `json:"accumulated_12m" db:"accumulated_12m"`   // Acumulado 12 meses
	ReferenceDate   time.Time `json:"reference_date" db:"reference_date"`     // Data de referência
	CreatedAt       time.Time `json:"created_at" db:"created_at"`

	// Constraint unique para evitar duplicatas
	// UNIQUE(year, month)
}

// CalculateRealReturn calcula a rentabilidade real descontando o IPCA
// Fórmula: ((1 + rentabilidade_nominal) / (1 + ipca)) - 1
func CalculateRealReturn(nominalReturn, ipcaRate float64) float64 {
	// Converter percentuais para decimal se necessário
	nominal := nominalReturn / 100
	ipca := ipcaRate / 100

	realReturn := ((1 + nominal) / (1 + ipca)) - 1

	// Retornar em percentual
	return realReturn * 100
}

// GetIPCAPeriod retorna o IPCA acumulado em um período
func GetIPCAPeriod(rates []IPCAHistory) float64 {
	if len(rates) == 0 {
		return 0
	}

	accumulated := 1.0
	for _, rate := range rates {
		accumulated *= (1 + rate.Rate/100)
	}

	return (accumulated - 1) * 100
}
