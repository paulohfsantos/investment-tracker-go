-- +goose Up
-- +goose StatementBegin

-- ============================================================================
-- TABELA: assets (Ativos Financeiros)
-- ============================================================================
CREATE TABLE IF NOT EXISTS assets (
    id BIGSERIAL PRIMARY KEY,
    ticker VARCHAR(20) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('STOCK', 'FII', 'BDR', 'ETF')),
    sector VARCHAR(100),
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_assets_ticker ON assets(ticker);
CREATE INDEX idx_assets_type ON assets(type);
CREATE INDEX idx_assets_sector ON assets(sector);

COMMENT ON TABLE assets IS 'Ativos financeiros (ações, FIIs, BDRs, ETFs)';

-- ============================================================================
-- TABELA: quotes (Cotações Históricas)
-- ============================================================================
CREATE TABLE IF NOT EXISTS quotes (
    id BIGSERIAL PRIMARY KEY,
    asset_id BIGINT REFERENCES assets(id) ON DELETE CASCADE,
    ticker VARCHAR(20) NOT NULL,
    price DECIMAL(18, 2) NOT NULL,
    change DECIMAL(10, 4),
    volume BIGINT,
    market_cap DECIMAL(20, 2),
    high DECIMAL(18, 2),
    low DECIMAL(18, 2),
    open DECIMAL(18, 2),
    close DECIMAL(18, 2),
    source VARCHAR(50) NOT NULL,
    fetched_at TIMESTAMP NOT NULL,
    quoted_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(ticker, quoted_at, source)
);

CREATE INDEX idx_quotes_asset_id ON quotes(asset_id);
CREATE INDEX idx_quotes_ticker ON quotes(ticker);
CREATE INDEX idx_quotes_quoted_at ON quotes(quoted_at DESC);
CREATE INDEX idx_quotes_ticker_date ON quotes(ticker, quoted_at DESC);

COMMENT ON TABLE quotes IS 'Histórico de cotações dos ativos';

-- ============================================================================
-- TABELA: dividends (Proventos)
-- ============================================================================
CREATE TABLE IF NOT EXISTS dividends (
    id BIGSERIAL PRIMARY KEY,
    asset_id BIGINT REFERENCES assets(id) ON DELETE CASCADE,
    ticker VARCHAR(20) NOT NULL,
    type VARCHAR(50) NOT NULL,
    value DECIMAL(18, 6) NOT NULL,
    payment_date DATE NOT NULL,
    ex_date DATE NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(ticker, ex_date, type)
);

CREATE INDEX idx_dividends_asset_id ON dividends(asset_id);
CREATE INDEX idx_dividends_ticker ON dividends(ticker);
CREATE INDEX idx_dividends_payment_date ON dividends(payment_date DESC);

COMMENT ON TABLE dividends IS 'Histórico de proventos (dividendos, JCP, rendimentos)';

-- ============================================================================
-- TABELA: operations (Operações de Compra/Venda)
-- ============================================================================
CREATE TABLE IF NOT EXISTS operations (
    id BIGSERIAL PRIMARY KEY,
    ticker VARCHAR(20) NOT NULL,
    type VARCHAR(10) NOT NULL CHECK (type IN ('BUY', 'SELL')),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    price DECIMAL(18, 2) NOT NULL CHECK (price > 0),
    total_value DECIMAL(18, 2) NOT NULL,
    fees DECIMAL(18, 2) DEFAULT 0,
    executed_at TIMESTAMP NOT NULL,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_operations_ticker ON operations(ticker);
CREATE INDEX idx_operations_executed_at ON operations(executed_at DESC);
CREATE INDEX idx_operations_type ON operations(type);

COMMENT ON TABLE operations IS 'Operações de compra e venda de ativos';

-- ============================================================================
-- TABELA: positions (Posições Consolidadas)
-- ============================================================================
CREATE TABLE IF NOT EXISTS positions (
    id BIGSERIAL PRIMARY KEY,
    ticker VARCHAR(20) NOT NULL UNIQUE,
    quantity INTEGER NOT NULL DEFAULT 0,
    average_price DECIMAL(18, 6) NOT NULL DEFAULT 0,
    total_invested DECIMAL(18, 2) NOT NULL DEFAULT 0,
    current_price DECIMAL(18, 2),
    current_value DECIMAL(18, 2),
    profit_loss DECIMAL(18, 2),
    profit_loss_percent DECIMAL(10, 4),
    dividends_received DECIMAL(18, 2) DEFAULT 0,
    last_updated TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_positions_ticker ON positions(ticker);
CREATE INDEX idx_positions_last_updated ON positions(last_updated DESC);

COMMENT ON TABLE positions IS 'Posições atuais consolidadas por ticker';

-- ============================================================================
-- TABELA: monthly_taxes (IR Mensal)
-- ============================================================================
CREATE TABLE IF NOT EXISTS monthly_taxes (
    id BIGSERIAL PRIMARY KEY,
    year INTEGER NOT NULL,
    month INTEGER NOT NULL CHECK (month BETWEEN 1 AND 12),
    total_sales DECIMAL(18, 2) DEFAULT 0,
    total_profit DECIMAL(18, 2) DEFAULT 0,
    total_loss DECIMAL(18, 2) DEFAULT 0,
    accumulated_loss DECIMAL(18, 2) DEFAULT 0,
    taxable_profit DECIMAL(18, 2) DEFAULT 0,
    tax_rate DECIMAL(5, 4) NOT NULL,
    tax_due DECIMAL(18, 2) DEFAULT 0,
    is_exempt BOOLEAN DEFAULT FALSE,
    darf_generated BOOLEAN DEFAULT FALSE,
    darf_due_date DATE,
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(year, month)
);

CREATE INDEX idx_monthly_taxes_year_month ON monthly_taxes(year DESC, month DESC);
CREATE INDEX idx_monthly_taxes_darf_due_date ON monthly_taxes(darf_due_date);

COMMENT ON TABLE monthly_taxes IS 'Cálculo consolidado de IR por mês';

-- ============================================================================
-- TABELA: operation_taxes (IR por Operação)
-- ============================================================================
CREATE TABLE IF NOT EXISTS operation_taxes (
    id BIGSERIAL PRIMARY KEY,
    operation_id BIGINT REFERENCES operations(id) ON DELETE CASCADE,
    ticker VARCHAR(20) NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('SWING_TRADE', 'DAY_TRADE')),
    sale_value DECIMAL(18, 2) NOT NULL,
    cost_basis DECIMAL(18, 2) NOT NULL,
    profit DECIMAL(18, 2) NOT NULL,
    tax_rate DECIMAL(5, 4) NOT NULL,
    tax_amount DECIMAL(18, 2) NOT NULL,
    year INTEGER NOT NULL,
    month INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_operation_taxes_operation_id ON operation_taxes(operation_id);
CREATE INDEX idx_operation_taxes_year_month ON operation_taxes(year, month);
CREATE INDEX idx_operation_taxes_ticker ON operation_taxes(ticker);

COMMENT ON TABLE operation_taxes IS 'Cálculo de IR por operação individual';

-- ============================================================================
-- TABELA: ipca_history (Histórico IPCA)
-- ============================================================================
CREATE TABLE IF NOT EXISTS ipca_history (
    id BIGSERIAL PRIMARY KEY,
    year INTEGER NOT NULL,
    month INTEGER NOT NULL CHECK (month BETWEEN 1 AND 12),
    rate DECIMAL(10, 6) NOT NULL,
    accumulated_year DECIMAL(10, 6),
    accumulated_12m DECIMAL(10, 6),
    reference_date DATE NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(year, month)
);

CREATE INDEX idx_ipca_year_month ON ipca_history(year DESC, month DESC);
CREATE INDEX idx_ipca_reference_date ON ipca_history(reference_date DESC);

COMMENT ON TABLE ipca_history IS 'Histórico mensal do IPCA para cálculo de rentabilidade real';

-- ============================================================================
-- TRIGGERS: updated_at automático
-- ============================================================================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_assets_updated_at BEFORE UPDATE ON assets
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_positions_updated_at BEFORE UPDATE ON positions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_monthly_taxes_updated_at BEFORE UPDATE ON monthly_taxes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS update_monthly_taxes_updated_at ON monthly_taxes;
DROP TRIGGER IF EXISTS update_positions_updated_at ON positions;
DROP TRIGGER IF EXISTS update_assets_updated_at ON assets;
DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS ipca_history;
DROP TABLE IF EXISTS operation_taxes;
DROP TABLE IF EXISTS monthly_taxes;
DROP TABLE IF EXISTS positions;
DROP TABLE IF EXISTS operations;
DROP TABLE IF EXISTS dividends;
DROP TABLE IF EXISTS quotes;
DROP TABLE IF EXISTS assets;

-- +goose StatementEnd