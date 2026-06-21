-- +goose Up
-- A result is the outcome recorded against one order line item (order_test).
-- v1 keeps a single current result per line item (UNIQUE order_test_id). The
-- reference interval that was applied is snapshotted onto the result so a report
-- printed later is unaffected by subsequent edits to the catalog's ranges.

CREATE TABLE results (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    order_test_id      uuid NOT NULL UNIQUE REFERENCES order_tests(id) ON DELETE CASCADE,
    value_numeric      double precision,
    value_text         text,
    unit               text,
    flag               text NOT NULL DEFAULT 'none'
                           CHECK (flag IN ('none', 'low', 'high', 'abnormal', 'no_range')),
    reference_low      double precision,
    reference_high     double precision,
    reference_text     text,
    reference_range_id uuid REFERENCES reference_ranges(id) ON DELETE SET NULL,
    reference_note     text,
    performed_by       text,
    resulted_at        timestamptz,
    comment            text,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS results;
