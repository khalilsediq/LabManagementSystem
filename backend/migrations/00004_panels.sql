-- +goose Up
-- Panels group tests that are commonly ordered together (CBC, Lipid Panel, ...).
-- Ordering a panel expands into its member tests as individual order line items.

CREATE TABLE panels (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code        text NOT NULL UNIQUE,
    name        text NOT NULL,
    description text,
    is_active   boolean NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE panel_tests (
    panel_id   uuid NOT NULL REFERENCES panels(id) ON DELETE CASCADE,
    test_id    uuid NOT NULL REFERENCES tests(id) ON DELETE CASCADE,
    sort_order int NOT NULL DEFAULT 0,
    PRIMARY KEY (panel_id, test_id)
);

CREATE INDEX idx_panel_tests_test ON panel_tests (test_id);

-- +goose Down
DROP TABLE IF EXISTS panel_tests;
DROP TABLE IF EXISTS panels;
