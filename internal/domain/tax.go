package domain

import "time"

// TaxType define o tipo de operação para IR
type TaxType string

const (
	TaxTypeSwingTrade TaxType = "SWING_TRADE" // Operação normal (15%)
	TaxTypeDayTrade   TaxType = "DAY_TRADE"   // Day trade (20%)
)

// MonthlyTax representa o cálculo de IR mensal
type MonthlyTax struct {
	ID              int64     `json:"id" db:"id"`
	Year            int       `json:"year" db:"year"`
	Month           int       `json:"month" db:"month"`
	TotalSales      float64   `json:"total_sales" db:"total_sales"`           // Total vendido no mês
	TotalProfit     float64   `json:"total_profit" db:"total_profit"`         // Lucro total
	TotalLoss       float64   `json:"total_loss" db:"total_loss"`             // Prejuízo total
	AccumulatedLoss float64   `json:"accumulated_loss" db:"accumulated_loss"` // Prejuízo acumulado de meses anteriores
	TaxableProfit   float64   `json:"taxable_profit" db:"taxable_profit"`     // Lucro tributável (após compensar prejuízos)
	TaxRate         float64   `json:"tax_rate" db:"tax_rate"`                 // Alíquota aplicada (15% ou 20%)
	TaxDue          float64   `json:"tax_due" db:"tax_due"`                   // Imposto a pagar
	IsExempt        bool      `json:"is_exempt" db:"is_exempt"`               // Isento (vendas < R$ 20k em ações)
	DarfGenerated   bool      `json:"darf_generated" db:"darf_generated"`     // DARF gerado
	DarfDueDate     time.Time `json:"darf_due_date" db:"darf_due_date"`       // Vencimento do DARF (último dia útil do mês seguinte)
	Notes           string    `json:"notes" db:"notes"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// CalculateTax calcula o imposto devido
func (m *MonthlyTax) CalculateTax() {
	// Lucro líquido = lucro - prejuízo do mês
	netProfit := m.TotalProfit - m.TotalLoss

	// Se teve prejuízo no mês, acumula para compensar no futuro
	if netProfit < 0 {
		m.AccumulatedLoss += -netProfit
		m.TaxableProfit = 0
		m.TaxDue = 0
		return
	}

	// Compensar prejuízos acumulados
	m.TaxableProfit = netProfit - m.AccumulatedLoss

	if m.TaxableProfit < 0 {
		// Ainda tem prejuízo a compensar
		m.AccumulatedLoss = -m.TaxableProfit
		m.TaxableProfit = 0
		m.TaxDue = 0
		return
	}

	// Zera prejuízo acumulado (foi compensado)
	m.AccumulatedLoss = 0

	// Verificar isenção (ações até R$ 20.000 no mês)
	if m.IsExempt {
		m.TaxDue = 0
		return
	}

	// Calcular imposto
	m.TaxDue = m.TaxableProfit * m.TaxRate
}

// SetDarfDueDate define a data de vencimento do DARF
// (último dia útil do mês seguinte à operação)
func (m *MonthlyTax) SetDarfDueDate() {
	// Primeiro dia do mês seguinte
	nextMonth := time.Date(m.Year, time.Month(m.Month+1), 1, 0, 0, 0, 0, time.UTC)

	// Último dia do mês seguinte
	lastDay := nextMonth.AddDate(0, 1, -1)

	// TODO: Ajustar para último dia útil (considerar feriados)
	m.DarfDueDate = lastDay
}

// OperationTax representa o IR de uma operação específica
type OperationTax struct {
	ID          int64     `json:"id" db:"id"`
	OperationID int64     `json:"operation_id" db:"operation_id"` // Referência à operação de venda
	Ticker      string    `json:"ticker" db:"ticker"`
	Type        TaxType   `json:"type" db:"type"`             // SWING_TRADE ou DAY_TRADE
	SaleValue   float64   `json:"sale_value" db:"sale_value"` // Valor da venda
	CostBasis   float64   `json:"cost_basis" db:"cost_basis"` // Preço médio * quantidade
	Profit      float64   `json:"profit" db:"profit"`         // Lucro (ou prejuízo se negativo)
	TaxRate     float64   `json:"tax_rate" db:"tax_rate"`     // 15% ou 20%
	TaxAmount   float64   `json:"tax_amount" db:"tax_amount"` // Imposto sobre esta operação
	Year        int       `json:"year" db:"year"`
	Month       int       `json:"month" db:"month"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// CalculateTax calcula o imposto da operação
func (o *OperationTax) CalculateTax() {
	o.Profit = o.SaleValue - o.CostBasis

	if o.Profit > 0 {
		o.TaxAmount = o.Profit * o.TaxRate
	} else {
		o.TaxAmount = 0
	}
}
