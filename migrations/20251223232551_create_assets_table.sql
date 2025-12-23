-- +goose Up
-- +goose StatementBegin

-- Tabela de ativos (ações, FIIs, BDRs)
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

-- Índices para performance
CREATE INDEX idx_assets_ticker ON assets(ticker);
CREATE INDEX idx_assets_type ON assets(type);
CREATE INDEX idx_assets_sector ON assets(sector);

-- Tabela de cotações históricas
CREATE TABLE IF NOT EXISTS quotes (
    id BIGSERIAL PRIMARY KEY,
    asset_id BIGINT NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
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
    
    -- Evitar duplicatas da mesma cotação
    UNIQUE(ticker, quoted_at, source)
);

-- Índices para queries rápidas
CREATE INDEX idx_quotes_asset_id ON quotes(asset_id);
CREATE INDEX idx_quotes_ticker ON quotes(ticker);
CREATE INDEX idx_quotes_quoted_at ON quotes(quoted_at DESC);
CREATE INDEX idx_quotes_ticker_date ON quotes(ticker, quoted_at DESC);

-- Tabela de dividendos/proventos
CREATE TABLE IF NOT EXISTS dividends (
    id BIGSERIAL PRIMARY KEY,
    asset_id BIGINT NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    ticker VARCHAR(20) NOT NULL,
    type VARCHAR(50) NOT NULL, -- DIVIDENDO, JCP, RENDIMENTO
    value DECIMAL(18, 6) NOT NULL,
    payment_date DATE NOT NULL,
    ex_date DATE NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    -- Evitar duplicatas
    UNIQUE(ticker, ex_date, type)
);

-- Índices
CREATE INDEX idx_dividends_asset_id ON dividends(asset_id);
CREATE INDEX idx_dividends_ticker ON dividends(ticker);
CREATE INDEX idx_dividends_payment_date ON dividends(payment_date DESC);

-- Trigger para atualizar updated_at automaticamente
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_assets_updated_at
    BEFORE UPDATE ON assets
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Comentários nas tabelas
COMMENT ON TABLE assets IS 'Ativos financeiros (ações, FIIs, BDRs, ETFs)';
COMMENT ON TABLE quotes IS 'Histórico de cotações dos ativos';
COMMENT ON TABLE dividends IS 'Histórico de proventos (dividendos, JCP, etc)';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS update_assets_updated_at ON assets;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS dividends;
DROP TABLE IF EXISTS quotes;
DROP TABLE IF EXISTS assets;

-- +goose StatementEnd