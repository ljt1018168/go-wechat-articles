CREATE TABLE IF NOT EXISTS orders (
	id           TEXT    PRIMARY KEY,
	tenant_id    TEXT    NOT NULL,
	customer     TEXT    NOT NULL,
	amount_cents INTEGER NOT NULL CHECK (amount_cents >= 0),
	status       TEXT    NOT NULL,
	created_at   TEXT    NOT NULL
);
