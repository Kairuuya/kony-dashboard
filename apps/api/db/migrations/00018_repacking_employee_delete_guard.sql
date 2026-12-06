-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION repacking_lock_crew() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    expected integer;
    present integer;
BEGIN
    IF TG_OP = 'UPDATE' AND NEW.employee_ids IS NOT DISTINCT FROM OLD.employee_ids THEN
        RETURN NEW;
    END IF;
    SELECT count(DISTINCT id) INTO expected FROM unnest(NEW.employee_ids) AS crew(id);
    SELECT count(*) INTO present FROM (
        SELECT id FROM employees WHERE id = ANY(NEW.employee_ids) ORDER BY id FOR KEY SHARE
    ) AS crew;
    IF expected <> present THEN
        RAISE EXCEPTION USING ERRCODE = '23503', MESSAGE = 'A repacking crew member does not exist';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER repacking_lock_crew_on_write
    BEFORE INSERT OR UPDATE OF employee_ids ON repacking_entries
    FOR EACH ROW EXECUTE FUNCTION repacking_lock_crew();

-- +goose StatementBegin
CREATE FUNCTION repacking_guard_crew_delete() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM repacking_entries WHERE employee_ids @> ARRAY[OLD.id]) THEN
        RAISE EXCEPTION USING ERRCODE = '23503', MESSAGE = 'Employee is assigned to a repacking entry';
    END IF;
    RETURN OLD;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER repacking_guard_crew_delete
    BEFORE DELETE ON employees FOR EACH ROW EXECUTE FUNCTION repacking_guard_crew_delete();

-- +goose Down
DROP TRIGGER repacking_guard_crew_delete ON employees;
DROP FUNCTION repacking_guard_crew_delete();
DROP TRIGGER repacking_lock_crew_on_write ON repacking_entries;
DROP FUNCTION repacking_lock_crew();
