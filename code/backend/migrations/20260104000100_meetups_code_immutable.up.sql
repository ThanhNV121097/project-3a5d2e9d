-- An invite code is already in people's chats once it is made: refuse any
-- change of it, whoever writes the row. The API never writes the column; this
-- is the second line. SQLSTATE 23514 is what apikit answers as 422.
CREATE FUNCTION chot_meetups_code_immutable() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF NEW.code IS DISTINCT FROM OLD.code THEN
        RAISE EXCEPTION 'meetups.code is immutable'
            USING ERRCODE = '23514', CONSTRAINT = 'trg_meetups_code_immutable';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER trg_meetups_code_immutable
    BEFORE UPDATE OF code ON meetups
    FOR EACH ROW EXECUTE FUNCTION chot_meetups_code_immutable();
