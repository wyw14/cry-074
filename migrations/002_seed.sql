INSERT INTO campaign_templates (id, name, version, archived, payload, created_at)
VALUES (
    'template-local-launch-v1',
    '本地活动发布模板',
    1,
    false,
    '{"id":"template-local-launch-v1","name":"本地活动发布模板","version":1,"variables":[{"name":"headline","default_value":"活动标题","required":true,"max_length":28},{"name":"subtitle","default_value":"活动副标题","required":true,"max_length":48}],"regions":[{"id":"brand-mark","kind":"asset","x":0.05,"y":0.05,"width":0.2,"height":0.12,"locked":true,"asset_role":"brand"},{"id":"headline","kind":"text","x":0.1,"y":0.35,"width":0.8,"height":0.2,"locked":false,"variable_ref":"headline"}],"referenced_asset_ids":[],"supported_sizes":["desktop","mobile"],"archived":false,"created_at":"2026-08-22T00:00:00Z"}'::jsonb,
    '2026-08-22T00:00:00Z'
)
ON CONFLICT (id) DO NOTHING;
