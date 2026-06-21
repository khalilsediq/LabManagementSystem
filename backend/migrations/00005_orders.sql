-- +goose Up
-- An order is one patient visit/transaction. Its line items (order_tests) are the
-- anchors that results attach to, so a repeat visit is a brand-new order with its
-- own independent results. The accession number is a human-friendly visit id.

CREATE SEQUENCE IF NOT EXISTS order_accession_seq START 10000;

CREATE TABLE orders (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    accession         text NOT NULL UNIQUE
                          DEFAULT ('A' || lpad(nextval('order_accession_seq')::text, 8, '0')),
    patient_id        uuid NOT NULL REFERENCES patients(id) ON DELETE RESTRICT,
    status            text NOT NULL DEFAULT 'ordered'
                          CHECK (status IN ('ordered', 'collected', 'in_progress', 'completed', 'cancelled')),
    ordered_at        timestamptz NOT NULL DEFAULT now(),
    ordering_provider text,
    note              text,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_orders_patient ON orders (patient_id);
CREATE INDEX idx_orders_ordered_at ON orders (ordered_at DESC);

CREATE TABLE order_tests (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id   uuid NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    test_id    uuid NOT NULL REFERENCES tests(id) ON DELETE RESTRICT,
    panel_id   uuid REFERENCES panels(id) ON DELETE SET NULL,
    status     text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'resulted', 'cancelled')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (order_id, test_id)
);

CREATE INDEX idx_order_tests_order ON order_tests (order_id);
CREATE INDEX idx_order_tests_test ON order_tests (test_id);

-- +goose Down
DROP TABLE IF EXISTS order_tests;
DROP TABLE IF EXISTS orders;
DROP SEQUENCE IF EXISTS order_accession_seq;
