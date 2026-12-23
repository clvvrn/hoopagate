-- Запросы к графу plant

LOAD 'age';
SET search_path = ag_catalog, "$user", public;

-- 1. Вершины и рёбра по меткам
SELECT tableoid::regclass AS label, count(*) FROM plant._ag_label_vertex GROUP BY 1
UNION ALL
SELECT tableoid::regclass, count(*) FROM plant._ag_label_edge GROUP BY 1;

-- 2. Вершина и ребро в формате agtype
SELECT * FROM cypher('plant', $$
    MATCH (s:Sheet)-[e:SOURCE_OF]->(c:Coil {num: 'Р-60312'}) RETURN s, e, c
$$) AS (sheet agtype, edge agtype, coil agtype);

-- 3. Иерархия
SELECT * FROM cypher('plant', $$
    MATCH (sh:Shop)-[:INCLUDES]->(sec:Section)-[:INCLUDES]->(u:Unit)-[:INCLUDES]->(wc:WorkCenter)
    RETURN sh.name, sec.name, u.name, wc.name
$$) AS (shop agtype, section agtype, unit agtype, work_center agtype);

-- 4. Генеалогия
SELECT * FROM cypher('plant', $$
    MATCH (h:Heat)-[:SOURCE_OF]->(b:Billet)-[:SOURCE_OF]->(s:Sheet)-[:SOURCE_OF]->(c:Coil)
    RETURN h.num, b.num, s.num, c.num, c.quality
$$) AS (heat agtype, billet agtype, sheet agtype, coil agtype, quality agtype);

-- 5. Сквозной запрос по иерархии и генеалогии
SELECT * FROM cypher('plant', $$
    MATCH (c:Coil {quality: 'брак'})<-[:SOURCE_OF*0..]-(o),
          (o)-[:PROCESSED_AT]->(wc:WorkCenter)<-[:INCLUDES]-(u:Unit)<-[:INCLUDES]-(:Section)<-[:INCLUDES]-(sh:Shop)
    RETURN c.num, o.num, sh.name, u.name, wc.name
$$) AS (coil agtype, object agtype, shop agtype, unit agtype, work_center agtype);

-- 6. Параметры обработки на ребре: где и при какой температуре обработан бракованный рулон
SELECT * FROM cypher('plant', $$
    MATCH (c:Coil {quality: 'брак'})-[e:PROCESSED_AT]->(wc:WorkCenter)
    RETURN c.num, wc.name, e.start_time, e.end_time, e.temp_c
$$) AS (coil agtype, work_center agtype, start_time agtype, end_time agtype, temp_c agtype);
