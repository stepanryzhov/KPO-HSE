CREATE TABLE accounts (
    user_id text PRIMARY KEY CHECK (user_id <> ''),
    balance_minor bigint NOT NULL DEFAULT 0 CHECK (balance_minor >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE inbox (
    event_id uuid PRIMARY KEY,
    order_id uuid NOT NULL UNIQUE,
    user_id text NOT NULL CHECK (user_id <> ''),
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    received_at timestamptz NOT NULL DEFAULT now(),
    processed_at timestamptz,
    result text CHECK (result IN ('SUCCEEDED', 'DECLINED')),
    CHECK ((processed_at IS NULL) = (result IS NULL))
);

CREATE INDEX inbox_pending_idx ON inbox (received_at, event_id)
    WHERE processed_at IS NULL;

CREATE TABLE outbox (
    event_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id uuid NOT NULL UNIQUE REFERENCES inbox (order_id),
    topic text NOT NULL,
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);

CREATE INDEX outbox_pending_idx ON outbox (created_at, event_id)
    WHERE published_at IS NULL;
