CREATE EXTENSION IF NOT EXISTS age;
LOAD 'age';
SET search_path = ag_catalog, "$user", public;

-- Повторный запуск удаляет данные графа.
SELECT drop_graph('plant', true) FROM ag_catalog.ag_graph WHERE name = 'plant';
SELECT create_graph('plant');
