INSERT INTO dictionary_kinds (slug, name, description, is_active)
VALUES (
    'cash_register_models',
    'Модели касс',
    'Модели контрольно-кассовой техники из реестра ФНС',
    TRUE
)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO dictionary_items (
    kind_id,
    value,
    label,
    sort_order,
    is_active,
    meta
)
SELECT
    k.id,
    m.name,
    m.name,
    CASE WHEN m.is_active THEN 0 ELSE 1000 END,
    m.is_active,
    jsonb_build_object(
        'manufacturer', m.manufacturer,
        'manufacturer_inn', m.manufacturer_inn,
        'version', m.version,
        'excluded_at', m.excluded_at,
        'excluded_reason', m.excluded_reason
    )
FROM cash_register_models AS m
JOIN dictionary_kinds AS k ON k.slug = 'cash_register_models'
ON CONFLICT (kind_id, value) DO NOTHING;
