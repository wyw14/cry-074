-- Keep the operational index catalogue data-driven so rerunning migrations
-- can add a missing index without recreating healthy ones.
DO $index_catalogue$
DECLARE
    specification record;
BEGIN
    FOR specification IN
        SELECT *
        FROM (VALUES
            ('campaigns_work_queue_idx', 'campaigns', '(state, updated_at DESC, owner_id)', ''),
            ('campaigns_release_window_idx', 'campaigns', '(window_start, window_end)', 'state <> ''archived'''),
            ('campaigns_payload_search_idx', 'campaigns', 'USING gin (payload jsonb_path_ops)', ''),
            ('assets_authorization_risk_idx', 'assets', '(authorized_to, status, updated_at DESC)', ''),
            ('export_tasks_active_campaign_idx', 'export_tasks', '(campaign_id, updated_at DESC)', 'state IN (''queued'', ''processing'')'),
            ('audit_resource_timeline_idx', 'audit_events', '(resource, resource_id, created_at DESC)', ''),
            ('todos_personal_queue_idx', 'todos', '(assignee_id, due_at, id)', 'completed = false'),
            ('release_reminders_dispatch_idx', 'release_reminders', '(remind_at, release_at, campaign_id)', 'sent_at IS NULL')
        ) AS catalogue(index_name, relation_name, access_expression, predicate)
    LOOP
        IF to_regclass('public.' || specification.index_name) IS NULL THEN
            EXECUTE format(
                'CREATE INDEX %I ON %I %s%s',
                specification.index_name,
                specification.relation_name,
                specification.access_expression,
                CASE
                    WHEN specification.predicate = '' THEN ''
                    ELSE ' WHERE ' || specification.predicate
                END
            );
        END IF;
    END LOOP;
END
$index_catalogue$;
