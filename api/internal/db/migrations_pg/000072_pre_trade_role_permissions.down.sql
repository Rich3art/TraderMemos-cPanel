DELETE FROM role_permissions
WHERE role_id = 'role-readonly-default'
  AND permission IN ('menu.pre_trade', 'trade_ideas.view');
