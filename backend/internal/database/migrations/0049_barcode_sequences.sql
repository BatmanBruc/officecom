-- Последовательности для генерации внутренних EAN-13 штрихкодов.
-- Стартовые значения выбраны выше существующих тестовых кодов.
CREATE SEQUENCE IF NOT EXISTS barcode_product_seq START WITH 1000000;
CREATE SEQUENCE IF NOT EXISTS barcode_action_seq START WITH 1000000;
CREATE SEQUENCE IF NOT EXISTS barcode_cartridge_seq START WITH 1000000;
CREATE SEQUENCE IF NOT EXISTS barcode_equipment_seq START WITH 1000000;
