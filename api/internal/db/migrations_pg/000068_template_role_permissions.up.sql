INSERT INTO role_permissions (role_id, permission)
VALUES
  ('role-readonly-default', 'menu.templates'),
  ('role-readonly-default', 'templates.view')
ON CONFLICT(role_id, permission) DO NOTHING;
