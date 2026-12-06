-- +goose Up
CREATE FUNCTION repacking_item_name_key(value TEXT) RETURNS TEXT
LANGUAGE SQL IMMUTABLE STRICT
RETURN regexp_replace(lower(value), '[-[:space:]‐‑–—]+', '', 'g');

CREATE TABLE repacking_cycle_name_aliases (
    item_number TEXT NOT NULL,
    work_center TEXT NOT NULL,
    legacy_name TEXT NOT NULL,
    PRIMARY KEY (item_number, work_center, legacy_name)
);

INSERT INTO repacking_cycle_name_aliases (item_number, work_center, legacy_name)
VALUES ('050607211007', 'SBA-29', 'Optima Dus 6 x 2.5 kg');

-- +goose StatementBegin
CREATE FUNCTION repacking_resolve_standard(erp_item TEXT, erp_name TEXT, erp_center TEXT)
RETURNS SETOF master_cycletime
LANGUAGE SQL STABLE AS $$
    WITH ranked AS (
        SELECT ct.*,
            CASE
                WHEN ct.item_number = erp_item THEN 1
                WHEN repacking_item_name_key(ct.item_number) = repacking_item_name_key(erp_name) THEN 2
                WHEN EXISTS (
                    SELECT 1 FROM repacking_cycle_name_aliases a
                    WHERE a.item_number = erp_item
                      AND repacking_work_center_key(a.work_center) = repacking_work_center_key(erp_center)
                      AND repacking_item_name_key(a.legacy_name) = repacking_item_name_key(ct.item_number)
                ) THEN 3
            END AS precedence
        FROM master_cycletime ct
        WHERE repacking_work_center_key(ct.work_center) = repacking_work_center_key(erp_center)
    ), best AS (
        SELECT * FROM ranked WHERE precedence = (SELECT min(precedence) FROM ranked)
    )
    SELECT ct.*
    FROM best
    JOIN master_cycletime ct ON ct.id = best.id
    WHERE (SELECT count(*) FROM (
        SELECT DISTINCT cycle_time_sec, mp, berat_per_kemasan FROM best
    ) AS standards) = 1
    ORDER BY (best.work_center = erp_center) DESC, best.id
    LIMIT 1;
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION repacking_resolve_standard(TEXT, TEXT, TEXT);
DROP TABLE repacking_cycle_name_aliases;
DROP FUNCTION repacking_item_name_key(TEXT);
