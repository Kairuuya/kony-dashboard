-- +goose Up
CREATE OR REPLACE FUNCTION repacking_item_name_key(value TEXT) RETURNS TEXT
LANGUAGE SQL IMMUTABLE STRICT
RETURN regexp_replace(
    regexp_replace(lower(value), '([0-9])[[:space:]]*grams?\M', '\1gr', 'g'),
    '[-[:space:]‐‑–—]+', '', 'g'
);

CREATE UNIQUE INDEX repacking_cycle_name_alias_sku_center
    ON repacking_cycle_name_aliases (item_number, repacking_work_center_key(work_center));

-- +goose Down
DROP INDEX repacking_cycle_name_alias_sku_center;
CREATE OR REPLACE FUNCTION repacking_item_name_key(value TEXT) RETURNS TEXT
LANGUAGE SQL IMMUTABLE STRICT
RETURN regexp_replace(lower(value), '[-[:space:]‐‑–—]+', '', 'g');
