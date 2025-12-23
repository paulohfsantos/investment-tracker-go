investment-tracker-br/
├── internal/
│ ├── domain/ # Entidades de negócio
│ │ ├── asset.go # Ação, FII, BDR
│ │ ├── operation.go # Compra/Venda
│ │ └── portfolio.go # Carteira calculada
│ │
│ ├── service/ # Lógica de negócio
│ │ ├── calculation/
│ │ │ ├── average_price.go
│ │ │ ├── profitability.go
│ │ │ └── real_return.go # Descontando IPCA
│ │ ├── taxation/
│ │ │ ├── income_tax.go # IR sobre operações
│ │ │ └── darf.go # Geração de DARF
│ │ └── portfolio_service.go
│ │
│ ├── integration/ # APIs externas
│ │ ├── brapi/
│ │ │ └── client.go
│ │ ├── hgbrasil/
│ │ │ └── client.go
│ │ └── bcb/ # Banco Central (IPCA)
│ │ └── client.go
│ │
│ └── api/
│ └── handlers/
│ ├── asset_handler.go # GET /api/v1/assets/:ticker
│ ├── portfolio_handler.go # POST /api/v1/portfolio/calculate
│ └── tax_handler.go # POST /api/v1/tax/calculate
│
└── pkg/
├── cache/ # Redis wrapper
└── httpclient/ # HTTP client com retry
