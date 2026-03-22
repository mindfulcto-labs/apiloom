-- Add NOTIFY trigger on relationships table for graph sync.
-- Reuses the existing notify_config_change() function from migration 001
-- (updated in 010 to include organization_id in payload).
CREATE TRIGGER trg_relationships_notify
    AFTER INSERT OR UPDATE OR DELETE ON relationships
    FOR EACH ROW
    EXECUTE FUNCTION notify_config_change();
