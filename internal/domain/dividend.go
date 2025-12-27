package domain

import "time"

// DividendType define os tipos de proventos
type DividendType string

const (
	DividendTypeDividendo   DividendType = "DIVIDENDO"   // Dividendo comum
	DividendTypeJCP         DividendType = "JCP"         // Juros sobre Capital Próprio
	DividendTypeRendimento  DividendType = "RENDIMENTO"  // Rendimento de FII
	DividendTypeBonificacao DividendType = "BONIFICACAO" // Bonificação em ações
)

// Dividend representa um provento (dividendo, JCP, rendimento de FII)
type Dividend struct {
	ID          int64     `json:"id" db:"id"`
	AssetID     int64     `json:"asset_id" db:"asset_id"`         // FK para assets
	Ticker      string    `json:"ticker" db:"ticker"`             // Ex: PETR4, MXRF11
	Type        string    `json:"type" db:"type"`                 // DIVIDENDO, JCP, RENDIMENTO
	Value       float64   `json:"value" db:"value"`               // Valor por ação/cota
	PaymentDate time.Time `json:"payment_date" db:"payment_date"` // Data de pagamento
	ExDate      time.Time `json:"ex_date" db:"ex_date"`           // Data ex-dividendo
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// IsValid valida se o dividendo tem dados mínimos
func (d *Dividend) IsValid() bool {
	return d.Ticker != "" && d.Value > 0 && !d.PaymentDate.IsZero()
}

// IsPaid verifica se o dividendo já foi pago
func (d *Dividend) IsPaid() bool {
	return time.Now().After(d.PaymentDate)
}

// IsEligible verifica se a data atual está antes da data ex-dividendo
// (para ser elegível ao recebimento, precisa comprar antes da data ex)
func (d *Dividend) IsEligible() bool {
	return time.Now().Before(d.ExDate)
}

// DaysUntilPayment retorna quantos dias faltam para o pagamento
func (d *Dividend) DaysUntilPayment() int {
	if d.IsPaid() {
		return 0
	}
	duration := time.Until(d.PaymentDate)
	return int(duration.Hours() / 24)
}

// CalculateTotalReceived calcula o total recebido dado a quantidade de ações
func (d *Dividend) CalculateTotalReceived(quantity int) float64 {
	return d.Value * float64(quantity)
}

// DividendYield calcula o dividend yield
// DY = (Dividendo / Preço da ação) * 100
func (d *Dividend) DividendYield(sharePrice float64) float64 {
	if sharePrice <= 0 {
		return 0
	}
	return (d.Value / sharePrice) * 100
}

// TypeDescription retorna a descrição do tipo de provento
func (d *Dividend) TypeDescription() string {
	switch DividendType(d.Type) {
	case DividendTypeDividendo:
		return "Dividendo"
	case DividendTypeJCP:
		return "Juros sobre Capital Próprio"
	case DividendTypeRendimento:
		return "Rendimento de FII"
	case DividendTypeBonificacao:
		return "Bonificação"
	default:
		return "Provento"
	}
}
