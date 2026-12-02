DROP TABLE      IF EXISTS payment.ledger_entries;
DROP TABLE      IF EXISTS payment.transactions;
DROP TABLE      IF EXISTS payment.wallets;
DROP TABLE      IF EXISTS payment.users;

DROP TYPE       IF EXISTS payment.wallets_status;
DROP FUNCTION   IF EXISTS payment.set_updated_at();

DROP SCHEMA     IF EXISTS payment CASCADE;