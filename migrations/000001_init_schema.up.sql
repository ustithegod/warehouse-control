CREATE TABLE items (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    sku TEXT NOT NULL UNIQUE,
    quantity BIGINT NOT NULL,
    location TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT items_quantity_non_negative CHECK (quantity >= 0)
);

CREATE INDEX items_name_idx ON items (name);
CREATE INDEX items_location_idx ON items (location);
CREATE INDEX items_created_at_idx ON items (created_at);

CREATE TABLE item_history (
    id BIGSERIAL PRIMARY KEY,
    item_id UUID NOT NULL,
    action TEXT NOT NULL,
    actor_id TEXT NOT NULL,
    actor_role TEXT NOT NULL,
    changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    old_data JSONB,
    new_data JSONB,
    CONSTRAINT item_history_action_valid CHECK (action IN ('insert', 'update', 'delete'))
);

CREATE INDEX item_history_item_id_idx ON item_history (item_id);
CREATE INDEX item_history_actor_id_idx ON item_history (actor_id);
CREATE INDEX item_history_changed_at_idx ON item_history (changed_at);
CREATE INDEX item_history_action_idx ON item_history (action);

CREATE OR REPLACE FUNCTION audit_items_changes()
RETURNS TRIGGER AS $$
DECLARE
    actor_id TEXT;
    actor_role TEXT;
BEGIN
    actor_id := COALESCE(current_setting('app.user_id', true), 'unknown');
    actor_role := COALESCE(current_setting('app.user_role', true), 'unknown');

    IF TG_OP = 'INSERT' THEN
        INSERT INTO item_history (item_id, action, actor_id, actor_role, old_data, new_data)
        VALUES (NEW.id, 'insert', actor_id, actor_role, NULL, to_jsonb(NEW));
        RETURN NEW;
    ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO item_history (item_id, action, actor_id, actor_role, old_data, new_data)
        VALUES (NEW.id, 'update', actor_id, actor_role, to_jsonb(OLD), to_jsonb(NEW));
        RETURN NEW;
    ELSIF TG_OP = 'DELETE' THEN
        INSERT INTO item_history (item_id, action, actor_id, actor_role, old_data, new_data)
        VALUES (OLD.id, 'delete', actor_id, actor_role, to_jsonb(OLD), NULL);
        RETURN OLD;
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER items_audit_trigger
AFTER INSERT OR UPDATE OR DELETE ON items
FOR EACH ROW
EXECUTE FUNCTION audit_items_changes();
