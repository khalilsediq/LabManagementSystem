-- +goose Up
-- Reference catalog seed. This is reference data (not user data): a starter set
-- of common tests, their sex/age-specific ranges, and three panels. It makes the
-- app immediately usable and exercises every flavour of reference range:
--   * sex-specific            (HGB, CREA, HDL)
--   * age-specific            (HGB child vs adult bands)
--   * one-sided upper bound   (CHOL, LDL, TRIG, HBA1C)
--   * one-sided lower bound   (HDL)
--   * qualitative             (UGLU, normal = 'Negative')

INSERT INTO tests (code, name, specimen, unit, result_type, decimal_places, price) VALUES
    ('GLU',   'Glucose, Fasting',            'Serum',       'mg/dL',   'numeric', 0,  5),
    ('HGB',   'Hemoglobin',                  'Whole Blood', 'g/dL',    'numeric', 1,  4),
    ('WBC',   'White Blood Cell Count',      'Whole Blood', '10^3/uL', 'numeric', 1,  4),
    ('PLT',   'Platelet Count',              'Whole Blood', '10^3/uL', 'numeric', 0,  4),
    ('CREA',  'Creatinine',                  'Serum',       'mg/dL',   'numeric', 2,  6),
    ('NA',    'Sodium',                      'Serum',       'mmol/L',  'numeric', 0,  5),
    ('K',     'Potassium',                   'Serum',       'mmol/L',  'numeric', 1,  5),
    ('TSH',   'Thyroid Stimulating Hormone', 'Serum',       'uIU/mL',  'numeric', 2, 12),
    ('CHOL',  'Total Cholesterol',           'Serum',       'mg/dL',   'numeric', 0,  6),
    ('HDL',   'HDL Cholesterol',             'Serum',       'mg/dL',   'numeric', 0,  6),
    ('LDL',   'LDL Cholesterol',             'Serum',       'mg/dL',   'numeric', 0,  6),
    ('TRIG',  'Triglycerides',               'Serum',       'mg/dL',   'numeric', 0,  6),
    ('HBA1C', 'Hemoglobin A1c',              'Whole Blood', '%',       'numeric', 1, 15),
    ('UGLU',  'Urine Glucose',               'Urine',       NULL,      'qualitative', 0, 3);

INSERT INTO reference_ranges (test_id, sex, age_min_days, age_max_days, range_low, range_high, normal_text, note)
SELECT t.id, v.sex, v.age_min, v.age_max, v.low, v.high, v.normal_text, v.note
FROM (VALUES
    ('GLU',   'any',    NULL::int, NULL::int, 70::float8, 99::float8,  NULL::text,  'Fasting'),
    ('HGB',   'any',    0,         4380,      11.0,       14.0,        NULL,        'Child (< 12y)'),
    ('HGB',   'male',   4380,      NULL,      13.5,       17.5,        NULL,        'Adult male'),
    ('HGB',   'female', 4380,      NULL,      12.0,       15.5,        NULL,        'Adult female'),
    ('WBC',   'any',    NULL,      NULL,      4.0,        11.0,        NULL,        NULL),
    ('PLT',   'any',    NULL,      NULL,      150,        400,         NULL,        NULL),
    ('CREA',  'male',   NULL,      NULL,      0.74,       1.35,        NULL,        'Adult male'),
    ('CREA',  'female', NULL,      NULL,      0.59,       1.04,        NULL,        'Adult female'),
    ('NA',    'any',    NULL,      NULL,      136,        145,         NULL,        NULL),
    ('K',     'any',    NULL,      NULL,      3.5,        5.1,         NULL,        NULL),
    ('TSH',   'any',    NULL,      NULL,      0.40,       4.00,        NULL,        NULL),
    ('CHOL',  'any',    NULL,      NULL,      NULL,       200,         NULL,        'Desirable < 200'),
    ('HDL',   'male',   NULL,      NULL,      40,         NULL,        NULL,        'Low if < 40'),
    ('HDL',   'female', NULL,      NULL,      50,         NULL,        NULL,        'Low if < 50'),
    ('LDL',   'any',    NULL,      NULL,      NULL,       130,         NULL,        'Optimal < 130'),
    ('TRIG',  'any',    NULL,      NULL,      NULL,       150,         NULL,        'Normal < 150'),
    ('HBA1C', 'any',    NULL,      NULL,      NULL,       5.7,         NULL,        'Normal < 5.7%'),
    ('UGLU',  'any',    NULL,      NULL,      NULL,       NULL,        'Negative',  NULL)
) AS v(test_code, sex, age_min, age_max, low, high, normal_text, note)
JOIN tests t ON t.code = v.test_code;

INSERT INTO panels (code, name, description) VALUES
    ('CBC',   'Complete Blood Count',  'Hemoglobin, white cells and platelets'),
    ('BMP',   'Basic Metabolic Panel', 'Glucose, creatinine and electrolytes'),
    ('LIPID', 'Lipid Panel',           'Total cholesterol, HDL, LDL and triglycerides');

INSERT INTO panel_tests (panel_id, test_id, sort_order)
SELECT p.id, t.id, v.ord
FROM (VALUES
    ('CBC',   'HGB',  1), ('CBC',   'WBC',  2), ('CBC', 'PLT', 3),
    ('BMP',   'GLU',  1), ('BMP',   'CREA', 2), ('BMP', 'NA',  3), ('BMP', 'K', 4),
    ('LIPID', 'CHOL', 1), ('LIPID', 'HDL',  2), ('LIPID', 'LDL', 3), ('LIPID', 'TRIG', 4)
) AS v(panel_code, test_code, ord)
JOIN panels p ON p.code = v.panel_code
JOIN tests  t ON t.code = v.test_code;

-- +goose Down
DELETE FROM panels WHERE code IN ('CBC', 'BMP', 'LIPID');
DELETE FROM tests  WHERE code IN ('GLU','HGB','WBC','PLT','CREA','NA','K','TSH','CHOL','HDL','LDL','TRIG','HBA1C','UGLU');
