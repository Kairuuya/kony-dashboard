-- +goose Up
CREATE FUNCTION repacking_work_center_key(value TEXT) RETURNS TEXT
LANGUAGE SQL IMMUTABLE STRICT
RETURN CASE regexp_replace(upper(value), '[-[:space:]]+', '', 'g')
    WHEN '29' THEN 'SBA29'
    WHEN '73' THEN 'SBA73'
    WHEN '79' THEN 'SBA79'
    WHEN '80' THEN 'SBA80'
    WHEN '81' THEN 'KONY81'
    WHEN '82' THEN 'KONY82'
    WHEN '92' THEN 'KONY92'
    WHEN '98' THEN 'KONY98'
    ELSE regexp_replace(upper(value), '[-[:space:]]+', '', 'g')
END;

-- +goose Down
DROP FUNCTION repacking_work_center_key(TEXT);
