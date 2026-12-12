-- Задача — рабочая единица инженера, без финансовых полей.
ALTER TABLE tasks
    DROP COLUMN IF EXISTS unit_price,
    DROP COLUMN IF EXISTS total_price,
    DROP COLUMN IF EXISTS initial_unit_price,
    DROP COLUMN IF EXISTS price_adjustment_comment,
    DROP COLUMN IF EXISTS price_adjusted_at;
