-- индексы под отчеты
CREATE INDEX idx_tasks_creator_created ON tasks (created_by, created_at);
CREATE INDEX idx_tasks_team_completed ON tasks (team_id, status, completed_at);
