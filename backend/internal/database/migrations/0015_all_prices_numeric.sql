-- Все денежные поля: копейки → дробные рубли.

ALTER TABLE services
    ALTER COLUMN base_price TYPE numeric(12,2)
    USING (base_price::numeric / 100);

ALTER TABLE orders
    ALTER COLUMN total_price TYPE numeric(12,2)
    USING (total_price::numeric / 100);

ALTER TABLE order_items
    ALTER COLUMN unit_price TYPE numeric(12,2)
    USING (unit_price::numeric / 100);

ALTER TABLE order_items
    ALTER COLUMN total_price TYPE numeric(12,2)
    USING (total_price::numeric / 100);

-- price_delta в схеме услуг.
UPDATE services
SET options = (
    SELECT COALESCE(jsonb_agg(
        CASE
            WHEN option ? 'choices' THEN
                jsonb_set(
                    option,
                    '{choices}',
                    (
                        SELECT COALESCE(jsonb_agg(
                            CASE
                                WHEN choice ? 'price_delta' THEN
                                    jsonb_set(
                                        choice,
                                        '{price_delta}',
                                        to_jsonb(((choice->>'price_delta')::numeric / 100))
                                    )
                                ELSE choice
                            END
                        ), '[]'::jsonb)
                        FROM jsonb_array_elements(option->'choices') AS choice
                    )
                )
            ELSE option
        END
    ), '[]'::jsonb)
    FROM jsonb_array_elements(options) AS option
)
WHERE jsonb_typeof(options) = 'array';

-- price_delta в снимках опций заказа.
UPDATE order_items
SET options = (
    SELECT COALESCE(jsonb_agg(
        CASE
            WHEN option ? 'price_delta' THEN
                jsonb_set(
                    option,
                    '{price_delta}',
                    to_jsonb(((option->>'price_delta')::numeric / 100))
                )
            ELSE option
        END
    ), '[]'::jsonb)
    FROM jsonb_array_elements(options) AS option
)
WHERE jsonb_typeof(options) = 'array';
