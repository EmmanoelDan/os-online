CREATE TABLE organizations (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name              text        NOT NULL,
    is_demo           boolean     NOT NULL DEFAULT false,
    next_order_number integer     NOT NULL DEFAULT 1,
    created_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id        uuid        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    name          text        NOT NULL,
    email         text        NOT NULL,
    password_hash text        NOT NULL,
    role          text        NOT NULL DEFAULT 'owner' CHECK (role IN ('owner', 'technician')),
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_key ON users (lower(email));

CREATE TABLE customers (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id     uuid        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    name       text        NOT NULL,
    phone      text        NOT NULL DEFAULT '',
    email      text        NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX customers_org_name_idx ON customers (org_id, lower(name));

CREATE TABLE service_orders (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id         uuid        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    number         integer     NOT NULL,
    customer_id    uuid        NOT NULL REFERENCES customers (id),
    device         text        NOT NULL,
    reported_issue text        NOT NULL,
    diagnosis      text        NOT NULL DEFAULT '',
    status         text        NOT NULL,
    price_cents    bigint      NOT NULL DEFAULT 0 CHECK (price_cents >= 0),
    tracking_code  text        NOT NULL UNIQUE,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (org_id, number)
);
CREATE INDEX service_orders_org_status_idx ON service_orders (org_id, status, created_at DESC);

CREATE TABLE order_events (
    id         bigserial PRIMARY KEY,
    order_id   uuid        NOT NULL REFERENCES service_orders (id) ON DELETE CASCADE,
    status     text        NOT NULL,
    note       text        NOT NULL DEFAULT '',
    author_id  uuid        REFERENCES users (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX order_events_order_idx ON order_events (order_id, created_at);
