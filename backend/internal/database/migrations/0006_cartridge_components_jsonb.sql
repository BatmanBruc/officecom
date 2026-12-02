-- Комплектующие обслуживания хранятся массивом JSON.
ALTER TABLE cartridge_maintenances
    ALTER COLUMN components TYPE jsonb
    USING CASE
        WHEN components IS NULL OR btrim(components) = '' THEN '[]'::jsonb
        WHEN components LIKE '[%' THEN components::jsonb
        ELSE to_jsonb(ARRAY[components])
    END;

ALTER TABLE cartridge_maintenances
    ALTER COLUMN components SET DEFAULT '[]'::jsonb;

ALTER TABLE cartridge_maintenances
    ALTER COLUMN components SET NOT NULL;
