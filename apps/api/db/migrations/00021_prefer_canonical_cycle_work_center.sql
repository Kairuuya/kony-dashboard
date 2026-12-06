-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION repacking_resolve_standard(erp_item TEXT, erp_name TEXT, erp_center TEXT)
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
          AND (
              ct.work_center = regexp_replace(repacking_work_center_key(erp_center), '^([A-Z]+)([0-9]+)$', '\1-\2')
              OR NOT EXISTS (
                  SELECT 1 FROM master_cycletime canonical
                  WHERE canonical.item_number = ct.item_number
                    AND canonical.work_center = regexp_replace(repacking_work_center_key(erp_center), '^([A-Z]+)([0-9]+)$', '\1-\2')
              )
          )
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
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION repacking_resolve_standard(erp_item TEXT, erp_name TEXT, erp_center TEXT)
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
