package domain

import "time"

// AssetType define os tipos de ativos
type AssetType string

const (
	AssetTypeStock AssetType = "STOCK" // Ação
	AssetTypeFII   AssetType = "FII"   // Fundo Imobiliário
	AssetTypeBDR   AssetType = "BDR"   // Brazilian Depositary Receipt
	AssetTypeETF   AssetType = "ETF"   // Exchange Traded Fund
)

// Asset representa um ativo financeiro (ação, FII, etc)
type Asset struct {
	ID          int64     `json:"id" db:"id"`
	Ticker      string    `json:"ticker" db:"ticker"`           // Ex: PETR4, MXRF11
	Name        string    `json:"name" db:"name"`               // Ex: Petrobras PN
	Type        AssetType `json:"type" db:"type"`               // STOCK, FII, BDR
	Sector      string    `json:"sector" db:"sector"`           // Ex: Petróleo e Gás
	Description string    `json:"description" db:"description"` // Descrição completa
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// Quote representa uma cotação de ativo em determinado momento
type Quote struct {
	ID        int64     `json:"id" db:"id"`
	AssetID   int64     `json:"asset_id" db:"asset_id"`
	Ticker    string    `json:"ticker" db:"ticker"`
	Price     float64   `json:"price" db:"price"`           // Preço atual
	Change    float64   `json:"change" db:"change"`         // Variação em %
	Volume    int64     `json:"volume" db:"volume"`         // Volume negociado
	MarketCap float64   `json:"market_cap" db:"market_cap"` // Valor de mercado
	High      float64   `json:"high" db:"high"`             // Máxima do dia
	Low       float64   `json:"low" db:"low"`               // Mínima do dia
	Open      float64   `json:"open" db:"open"`             // Abertura
	Close     float64   `json:"close" db:"close"`           // Fechamento anterior
	Source    string    `json:"source" db:"source"`         // brapi, hgbrasil, etc
	FetchedAt time.Time `json:"fetched_at" db:"fetched_at"` // Quando foi buscado
	QuotedAt  time.Time `json:"quoted_at" db:"quoted_at"`   // Data/hora da cotação
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Dividend representa um provento (dividendo, JCP, etc)
type Dividend struct {
	ID          int64     `json:"id" db:"id"`
	AssetID     int64     `json:"asset_id" db:"asset_id"`
	Ticker      string    `json:"ticker" db:"ticker"`
	Type        string    `json:"type" db:"type"`                 // DIVIDENDO, JCP, RENDIMENTO
	Value       float64   `json:"value" db:"value"`               // Valor por ação
	PaymentDate time.Time `json:"payment_date" db:"payment_date"` // Data de pagamento
	ExDate      time.Time `json:"ex_date" db:"ex_date"`           // Data ex-dividendo
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}
