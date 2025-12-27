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