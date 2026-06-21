-- +goose Up
-- Test catalog: each row is one orderable analyte. Numeric tests are flagged
-- against reference ranges; qualitative tests are compared to an expected normal
-- text value; free-text tests are never flagged.

CREATE TABLE tests (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code           text NOT NULL UNIQUE,
    name           text NOT NULL,
    specimen       text,
    unit           text,
    result_type    text NOT NULL DEFAULT 'numeric' CHECK (result_type IN ('numeric', 'qualitative', 'text')),
    decimal_places int  NOT NULL DEFAULT 1 CHECK (decimal_places BETWEEN 0 AND 6),
    price          double precision,
    is_active      boolean NOT NULL DEFAULT true,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_tests_name ON tests (lower(name));
CREATE INDEX idx_tests_active ON tests (is_active);

-- +goose Down
DROP TABLE IF EXISTS tests;
