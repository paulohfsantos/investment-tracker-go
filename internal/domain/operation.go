package domain

import "time"

// OperationType define o tipo de operação
type OperationType string

const (
	OperationTypeBuy  OperationType = "BUY"  // Compra
	OperationTypeSell OperationType = "SELL" // Venda
)

// Operation representa uma operação de compra/venda
type Operation struct {
	ID          int64         `json:"id" db:"id"`
	Ticker      string        `json:"ticker" db:"ticker"`           // Ex: PETR4
	Type        OperationType `json:"type" db:"type"`               // BUY ou SELL
	Quantity    int           `json:"quantity" db:"quantity"`       // Quantidade de ações
	Price       float64       `json:"price" db:"price"`             // Preço por ação
	TotalValue  float64       `json:"total_value" db:"total_value"` // Quantidade * Preço
	Fees        float64       `json:"fees" db:"fees"`               // Taxas (corretagem, emolumentos)
	ExecutedAt  time.Time     `json:"executed_at" db:"executed_at"` // Data/hora da operação
	Description string        `json:"description" db:"description"` // Observações
	CreatedAt   time.Time     `json:"created_at" db:"created_at"`
}

// CalculateTotalValue calcula o valor total da operação
func (o *Operation) CalculateTotalValue() {
	o.TotalValue = float64(o.Quantity) * o.Price
}

// CalculateTotalCost calcula o custo total incluindo taxas
func (o *Operation) TotalCost() float64 {
	if o.Type == OperationTypeBuy {
		return o.TotalValue + o.Fees
	}
	// Em venda, as taxas reduzem o valor recebido
	return o.TotalValue - o.Fees
}

// IsValid valida se a operação está consistente
func (o *Operation) IsValid() bool {
	if o.Ticker == "" || o.Quantity <= 0 || o.Price <= 0 {
		return false
	}
	if o.Type != OperationTypeBuy && o.Type != OperationTypeSell {
		return false
	}
	return true
}