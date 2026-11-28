-- One-time destructive reset before switching from JSONB to relational tables.
-- This script only runs against the database named pingo.
BEGIN;
DO $$
BEGIN
    IF current_database() <> 'pingo' THEN
        RAISE EXCEPTION 'Refusing to reset a database other than pingo';
    END IF;
END
$$;
DROP TABLE IF EXISTS public.subscriptions;
DROP TABLE IF EXISTS public.users;
DROP TABLE IF EXISTS public.schema_migrations;
COMMIT;
