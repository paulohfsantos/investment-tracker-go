package domain

import "time"

// Position representa a posição atual em um ativo
type Position struct {
	ID               int64     `json:"id" db:"id"`
	Ticker           string    `json:"ticker" db:"ticker"`
	Quantity         int       `json:"quantity" db:"quantity"`                   // Quantidade atual
	AveragePrice     float64   `json:"average_price" db:"average_price"`         // Preço médio de compra
	TotalInvested    float64   `json:"total_invested" db:"total_invested"`       // Total investido
	CurrentPrice     float64   `json:"current_price" db:"current_price"`         // Preço atual de mercado
	CurrentValue     float64   `json:"current_value" db:"current_value"`         // Valor atual (quantidade * preço atual)
	ProfitLoss       float64   `json:"profit_loss" db:"profit_loss"`             // Lucro/Prejuízo (R$)
	ProfitLossPercent float64  `json:"profit_loss_percent" db:"profit_loss_percent"` // Lucro/Prejuízo (%)
	DividendsReceived float64  `json:"dividends_received" db:"dividends_received"` // Total de dividendos recebidos
	LastUpdated      time.Time `json:"last_updated" db:"last_updated"`           // Última atualização
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

// CalculateMetrics recalcula todas as métricas da posição
func (p *Position) CalculateMetrics() {
	p.CurrentValue = float64(p.Quantity) * p.CurrentPrice
	p.ProfitLoss = p.CurrentValue - p.TotalInvested
	
	if p.TotalInvested > 0 {
		p.ProfitLossPercent = (p.ProfitLoss / p.TotalInvested) * 100
	}
}

// TotalReturn retorna o retorno total incluindo dividendos
func (p *Position) TotalReturn() float64 {
	return p.ProfitLoss + p.DividendsReceived
}

// TotalReturnPercent retorna o retorno total em percentual
func (p *Position) TotalReturnPercent() float64 {
	if p.TotalInvested > 0 {
		return (p.TotalReturn() / p.TotalInvested) * 100
	}
	return 0
}

// Portfolio representa uma carteira completa
type Portfolio struct {
	Positions         []Position `json:"positions"`
	TotalInvested     float64    `json:"total_invested"`
	CurrentValue      float64    `json:"current_value"`
	TotalProfitLoss   float64    `json:"total_profit_loss"`
	TotalProfitLossPercent float64 `json:"total_profit_loss_percent"`
	DividendsReceived float64    `json:"dividends_received"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// CalculateTotals recalcula os totais da carteira
func (p *Portfolio) CalculateTotals() {
	p.TotalInvested = 0
	p.CurrentValue = 0
	p.DividendsReceived = 0

	for _, pos := range p.Positions {
		p.TotalInvested += pos.TotalInvested
		p.CurrentValue += pos.CurrentValue
		p.DividendsReceived += pos.DividendsReceived
	}

	p.TotalProfitLoss = p.CurrentValue - p.TotalInvested
	
	if p.TotalInvested > 0 {
		p.TotalProfitLossPercent = (p.TotalProfitLoss / p.TotalInvested) * 100
	}

	p.UpdatedAt = time.Now()
}