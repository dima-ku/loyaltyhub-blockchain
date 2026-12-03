CREATE TABLE IF NOT EXISTS schema_migrations (
    version bigint PRIMARY KEY,
    applied_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id uuid PRIMARY KEY,
    email text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    name text NOT NULL,
    role text NOT NULL CHECK (role IN ('client', 'partner', 'admin')),
    ethereum_address text,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE partners (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL UNIQUE REFERENCES users(id),
    company_name text NOT NULL,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'active', 'inactive')),
    bonus_percent integer CHECK (bonus_percent BETWEEN 1 AND 100),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE wallets (
    user_id uuid PRIMARY KEY REFERENCES users(id),
    balance bigint NOT NULL DEFAULT 0 CHECK (balance >= 0),
    reserved bigint NOT NULL DEFAULT 0 CHECK (reserved >= 0 AND reserved <= balance),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE purchases (
    id uuid PRIMARY KEY,
    partner_id uuid NOT NULL REFERENCES partners(id),
    client_id uuid NOT NULL REFERENCES users(id),
    external_id text NOT NULL,
    amount_rub bigint NOT NULL CHECK (amount_rub > 0),
    bonus_lt bigint NOT NULL CHECK (bonus_lt > 0),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'failed')),
    tx_hash text,
    error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (partner_id, external_id)
);

CREATE TABLE redemptions (
    id uuid PRIMARY KEY,
    client_id uuid NOT NULL REFERENCES users(id),
    partner_id uuid NOT NULL REFERENCES partners(id),
    amount_lt bigint NOT NULL CHECK (amount_lt > 0),
    status text NOT NULL DEFAULT 'pending_partner'
        CHECK (status IN ('pending_partner', 'pending_blockchain', 'confirmed', 'rejected', 'failed')),
    tx_hash text,
    error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE operations (
    id uuid PRIMARY KEY,
    kind text NOT NULL CHECK (kind IN ('mint', 'burn')),
    entity_id uuid NOT NULL,
    user_id uuid NOT NULL REFERENCES users(id),
    partner_id uuid NOT NULL REFERENCES partners(id),
    amount_lt bigint NOT NULL CHECK (amount_lt > 0),
    status text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'submitted', 'confirmed', 'failed')),
    tx_hash text UNIQUE,
    attempts integer NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (kind, entity_id)
);

CREATE INDEX operations_due_idx ON operations (next_attempt_at)
    WHERE status IN ('queued', 'submitted');
CREATE INDEX purchases_partner_idx ON purchases (partner_id, created_at DESC);
CREATE INDEX redemptions_partner_idx ON redemptions (partner_id, created_at DESC);
CREATE INDEX redemptions_client_idx ON redemptions (client_id, created_at DESC);

CREATE TABLE mock_partners (
    partner_id uuid PRIMARY KEY REFERENCES partners(id),
    active boolean NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE mock_wallets (
    user_id uuid PRIMARY KEY REFERENCES users(id),
    balance bigint NOT NULL DEFAULT 0 CHECK (balance >= 0),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE mock_transactions (
    operation_id uuid PRIMARY KEY,
    tx_hash text NOT NULL UNIQUE,
    kind text NOT NULL CHECK (kind IN ('mint', 'burn')),
    user_id uuid NOT NULL REFERENCES users(id),
    partner_id uuid NOT NULL REFERENCES partners(id),
    amount_lt bigint NOT NULL CHECK (amount_lt > 0),
    status text NOT NULL CHECK (status IN ('pending', 'confirmed', 'failed')),
    confirm_at timestamptz NOT NULL,
    error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    confirmed_at timestamptz
);

CREATE TABLE mock_supply (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    total_supply bigint NOT NULL DEFAULT 0 CHECK (total_supply >= 0)
);
INSERT INTO mock_supply (singleton, total_supply) VALUES (true, 0);

CREATE TABLE platform_obligations (
    partner_id uuid PRIMARY KEY REFERENCES partners(id),
    payable_to_platform bigint NOT NULL DEFAULT 0 CHECK (payable_to_platform >= 0),
    receivable_from_platform bigint NOT NULL DEFAULT 0 CHECK (receivable_from_platform >= 0),
    updated_at timestamptz NOT NULL DEFAULT now()
);
