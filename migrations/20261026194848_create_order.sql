-- +goose Up
CREATE TABLE orders (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    user_email VARCHAR(255) NOT NULL,
    total_price NUMERIC(12, 0),
    payment_method VARCHAR(50),
    payment_code VARCHAR(100),
    status VARCHAR(50) NOT NULL DEFAULT 'processing',
    failure_reason TEXT,
    expires_at TIMESTAMPTZ,
    pending_at TIMESTAMPTZ,
    paid_at TIMESTAMPTZ,
    expired_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT orders_status_check
        CHECK (status IN ('processing', 'pending', 'confirming', 'paid', 'cancelled', 'expired'))
);

CREATE TABLE order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders (id),
    event_id UUID NOT NULL,
    ticket_id UUID NOT NULL,
    ticket_name VARCHAR(255),
    event_name VARCHAR(200) NOT NULL DEFAULT '',
    quantity INTEGER NOT NULL,
    price NUMERIC(12, 0),
    subtotal NUMERIC(12, 0),
    valid_on TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT order_items_quantity_check CHECK (quantity > 0)
);

CREATE TABLE order_attendees (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_item_id UUID NOT NULL REFERENCES order_items (id),
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(20),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX orders_user_id_idx
    ON orders (user_id)
    WHERE deleted_at IS NULL;

CREATE INDEX orders_status_expires_at_idx
    ON orders (status, expires_at)
    WHERE deleted_at IS NULL;

CREATE INDEX orders_paid_at_idx
    ON orders (paid_at)
    WHERE deleted_at IS NULL AND status = 'paid';

CREATE INDEX orders_pending_at_idx
    ON orders (pending_at)
    WHERE deleted_at IS NULL AND status = 'pending';

CREATE INDEX order_items_order_id_idx
    ON order_items (order_id);

CREATE INDEX order_attendees_order_item_id_idx
    ON order_attendees (order_item_id);

CREATE TABLE issued_tickets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_attendee_id UUID NOT NULL UNIQUE REFERENCES order_attendees (id),
    code VARCHAR(12) NOT NULL UNIQUE,
    status VARCHAR(50) NOT NULL DEFAULT 'valid',
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT issued_tickets_status_check CHECK (status IN ('valid', 'used'))
);

-- +goose Down
DROP TABLE IF EXISTS issued_tickets;
DROP TABLE IF EXISTS order_attendees;
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;
