-- +goose Up
-- Reference ranges are sex- and age-specific. A test may have several ranges
-- (e.g. neonate / child / adult-male / adult-female). Age is stored in DAYS so
-- neonatal precision is possible. The service layer selects the most specific
-- applicable range when a result is entered:
--   applies if  sex matches (or range.sex='any')
--           and (age_min_days IS NULL OR age >= age_min_days)
--           and (age_max_days IS NULL OR age <  age_max_days)

CREATE TABLE reference_ranges (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    test_id     uuid NOT NULL REFERENCES tests(id) ON DELETE CASCADE,
    sex         text NOT NULL DEFAULT 'any' CHECK (sex IN ('male', 'female', 'any')),
    age_min_days int CHECK (age_min_days >= 0),
    age_max_days int CHECK (age_max_days >= 0),
    range_low   double precision,
    range_high  double precision,
    normal_text text,
    note        text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT reference_ranges_age_order
        CHECK (age_min_days IS NULL OR age_max_days IS NULL OR age_min_days < age_max_days),
    CONSTRAINT reference_ranges_has_bound
        CHECK (range_low IS NOT NULL OR range_high IS NOT NULL OR normal_text IS NOT NULL)
);

CREATE INDEX idx_reference_ranges_test ON reference_ranges (test_id);

-- +goose Down
DROP TABLE IF EXISTS reference_ranges;
