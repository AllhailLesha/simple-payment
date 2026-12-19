CREATE SCHEMA IF NOT EXISTS payment;

CREATE TABLE payment.users (
    id          UUID                        PRIMARY KEY,
    version     BIGINT          NOT NULL    DEFAULT 1,
    name        VARCHAR(255)    NOT NULL    CHECK(char_length(name) BETWEEN 3 AND 255),
    created_at  TIMESTAMPTZ     NOT NULL    DEFAULT CURRENT_TIMESTAMP
);

CREATE TYPE payment.wallets_status AS ENUM (
    'active',
    'frozen',
    'closed'
);

CREATE TABLE payment.wallets (
    id          UUID                                PRIMARY KEY,
    version     BIGINT                  NOT NULL    DEFAULT 1,
    name        VARCHAR(100)            NOT NULL                                CHECK(char_length(name) BETWEEN 1 AND 100),
    balance     BIGINT                  NOT NULL    DEFAULT 1000                CHECK(balance >= 0),
    currency    CHAR(3)                 NOT NULL    DEFAULT 'RUB'               CHECK(currency ~ '^[A-Z]{3}$'),
    status      payment.wallets_status  NOT NULL    DEFAULT 'active',
    created_at  TIMESTAMPTZ             NOT NULL    DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMPTZ,
    user_id     UUID                    NOT NULL    REFERENCES payment.users(id)
);


CREATE TABLE payment.transactions (
    id              UUID                        PRIMARY KEY,
    title           VARCHAR(255)    NOT NULL    CHECK(char_length(title) BETWEEN 1 and 255),
    idempotency_key UUID            NOT NULL    UNIQUE,
    created_at      TIMESTAMPTZ     NOT NULL    DEFAULT CURRENT_TIMESTAMP
);


CREATE TABLE payment.ledger_entries (
    id              UUID                    PRIMARY KEY,
    transaction_id  UUID        NOT NULL    REFERENCES payment.transactions(id),
    wallet_id       UUID        NOT NULL    REFERENCES payment.wallets(id),
    amount          BIGINT      NOT NULL    CHECK( amount <> 0),
    created_at      TIMESTAMPTZ NOT NULL    DEFAULT CURRENT_TIMESTAMP
);  

CREATE INDEX idx_wallet_user_id     ON payment.wallets(user_id);
CREATE INDEX idx_tx_created_at      ON payment.transactions(created_at DESC);
CREATE INDEX idx_ledger_wallet      ON payment.ledger_entries(wallet_id, created_at DESC);
CREATE INDEX idx_ledger_transaction ON payment.ledger_entries(transaction_id);


CREATE OR REPLACE FUNCTION payment.set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_wallets_updated_at
BEFORE UPDATE ON payment.wallets
FOR EACH ROW
EXECUTE FUNCTION payment.set_updated_at();