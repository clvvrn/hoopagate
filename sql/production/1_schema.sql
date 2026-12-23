CREATE EXTENSION IF NOT EXISTS age;
LOAD 'age';
SET search_path = ag_catalog, "$user", public;

-- Повторный запуск удаляет данные графа.
SELECT drop_graph('production', true) FROM ag_catalog.ag_graph WHERE name = 'production';
SELECT create_graph('production');

-- Вершины
SELECT create_vlabel('production', 'Equipment');
SELECT create_vlabel('production', 'MaterialClass');
SELECT create_vlabel('production', 'MaterialDefinition');
SELECT create_vlabel('production', 'MaterialLot');
SELECT create_vlabel('production', 'ProcessSegment');
SELECT create_vlabel('production', 'SegmentResponse');

-- Рёбра
SELECT create_elabel('production', 'CONTAINS');
SELECT create_elabel('production', 'MEMBER_OF');
SELECT create_elabel('production', 'INSTANCE_OF');
SELECT create_elabel('production', 'NEXT');
SELECT create_elabel('production', 'MATERIAL');
SELECT create_elabel('production', 'EQUIPMENT');
