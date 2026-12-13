INSERT INTO role_permissions (role_id, permission)
VALUES
  ('role-readonly-default', 'menu.pre_trade'),
  ('role-readonly-default', 'trade_ideas.view')
ON CONFLICT DO NOTHING;
