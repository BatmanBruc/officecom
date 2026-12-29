ALTER TABLE users
    ADD COLUMN IF NOT EXISTS sections jsonb NOT NULL DEFAULT '[]'::jsonb;

UPDATE users
SET sections = CASE role
    WHEN 'manager' THEN '["orders","tasks","task_types","equipment","equipment_exemplars","equipment_types","dictionaries","products"]'::jsonb
    WHEN 'engineer' THEN '["orders","tasks","equipment","equipment_exemplars"]'::jsonb
    WHEN 'admin' THEN '["orders","tasks","task_types","catalog","equipment","equipment_exemplars","warehouse","equipment_types","dictionaries","products","team","users"]'::jsonb
    ELSE '[]'::jsonb
END
WHERE role <> 'client'
  AND (sections IS NULL OR sections = '[]'::jsonb);
