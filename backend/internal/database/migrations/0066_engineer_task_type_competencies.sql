-- Компетенции инженеров: вместо услуг — типы задач.
CREATE TABLE IF NOT EXISTS engineer_task_type_competencies (
    user_id uuid NOT NULL,
    task_type_id uuid NOT NULL,
    CONSTRAINT engineer_task_type_competencies_pkey PRIMARY KEY (user_id, task_type_id),
    CONSTRAINT fk_engineer_task_type_competencies_user
        FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_engineer_task_type_competencies_task_type
        FOREIGN KEY (task_type_id) REFERENCES task_types (id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_engineer_task_type_competencies_type
    ON engineer_task_type_competencies (task_type_id);

-- Существующие компетенции по услугам переносим на типы задач, которым эти
-- услуги принадлежат.
DO $$
BEGIN
    IF to_regclass('engineer_competencies') IS NOT NULL THEN
        INSERT INTO engineer_task_type_competencies (user_id, task_type_id)
        SELECT DISTINCT ec.user_id, tts.task_type_id
        FROM engineer_competencies ec
        JOIN task_type_services tts ON tts.service_id = ec.service_id
        ON CONFLICT DO NOTHING;

        DROP TABLE engineer_competencies;
    END IF;
END $$;
