-- Данные графа plant

LOAD 'age';
SET search_path = ag_catalog, "$user", public;

-- 1. Иерархия
SELECT * FROM cypher('plant', $$
    CREATE (kkc:Shop {name: 'ККЦ'})
               -[:INCLUDES]->(:Section {name: 'Конвертерный участок'})
               -[:INCLUDES]->(:Unit {name: 'Конвертер №1'})
               -[:INCLUDES]->(:WorkCenter {name: 'Продувка'}),
           (kkc)-[:INCLUDES]->(:Section {name: 'Участок разливки'})
               -[:INCLUDES]->(:Unit {name: 'МНЛЗ-1'})
               -[:INCLUDES]->(:WorkCenter {name: 'Ручей 1'}),
           (:Shop {name: 'ЛПЦ'})
               -[:INCLUDES]->(:Section {name: 'Участок горячей прокатки'})
               -[:INCLUDES]->(mill:Unit {name: 'Стан 2000'})
               -[:INCLUDES]->(:WorkCenter {name: 'Чистовая группа клетей'}),
           (mill)-[:INCLUDES]->(:WorkCenter {name: 'Моталка №1'})
$$) AS (v agtype);

-- 2. Генеалогия
SELECT * FROM cypher('plant', $$
    MATCH (blow:WorkCenter {name: 'Продувка'}), (strand:WorkCenter {name: 'Ручей 1'}),
          (finish:WorkCenter {name: 'Чистовая группа клетей'}), (coiler:WorkCenter {name: 'Моталка №1'})
    CREATE (h:Heat {num: 'П-1157', grade: '09Г2С'})-[:PROCESSED_AT {start_time: '2026-10-01T08:00', end_time: '2026-10-01T08:45', temp_c: 1650}]->(blow),
           (h)-[:SOURCE_OF]->(b:Billet {num: 'З-48213', weight_t: 24.6})-[:PROCESSED_AT {start_time: '2026-10-01T09:00', end_time: '2026-10-01T09:50', temp_c: 1545}]->(strand),
           (b)-[:SOURCE_OF]->(s:Sheet {num: 'Л-5021', thickness_mm: 4.0})-[:PROCESSED_AT {start_time: '2026-10-01T13:00', end_time: '2026-10-01T13:04', temp_c: 860}]->(finish),
           (s)-[:SOURCE_OF]->(:Coil {num: 'Р-60311', weight_t: 12.1, quality: 'годен'})-[:PROCESSED_AT {start_time: '2026-10-01T13:04', end_time: '2026-10-01T13:06', temp_c: 640}]->(coiler),
           (s)-[:SOURCE_OF]->(:Coil {num: 'Р-60312', weight_t: 12.2, quality: 'брак'})-[:PROCESSED_AT {start_time: '2026-10-01T13:06', end_time: '2026-10-01T13:08', temp_c: 655}]->(coiler)
$$) AS (v agtype);
