-- Запросы к графу production

LOAD 'age';
SET search_path = ag_catalog, "$user", public;

-- 1. Вершины и рёбра по меткам
SELECT tableoid::regclass AS label, count(*) FROM production._ag_label_vertex GROUP BY 1
UNION ALL
SELECT tableoid::regclass, count(*) FROM production._ag_label_edge GROUP BY 1
ORDER BY 1;

-- 2. Путь от площадки до каждого конечного узла оборудования
SELECT * FROM cypher('production', $$
    MATCH p = (:Equipment {level: 'Site'})-[:CONTAINS*]->(leaf:Equipment)
    WHERE NOT (leaf)-[:CONTAINS]->()
    RETURN [n IN nodes(p) | n.name]
$$) AS (path agtype);

-- 3. Норматив
SELECT * FROM cypher('production', $$
    MATCH (seg:ProcessSegment)-[:EQUIPMENT]->(e:Equipment)
    OPTIONAL MATCH (inp:MaterialClass)-[:MATERIAL]->(seg)
    OPTIONAL MATCH (seg)-[:MATERIAL]->(out:MaterialClass)
    RETURN seg.name, inp.name, out.name, collect(e.name)
$$) AS (segment agtype, input agtype, output agtype, equipment agtype);

-- 4. Обратная генеалогия бракованного рулона с операциями, оборудованием и цехом
SELECT * FROM cypher('production', $$
    MATCH (c:MaterialLot {status: 'брак'})<-[:MATERIAL*]-(op:SegmentResponse)-[:INSTANCE_OF]->(seg:ProcessSegment),
          (op)-[:EQUIPMENT]->(e:Equipment)<-[:CONTAINS*]-(area:Equipment {level: 'Area'})
    RETURN c.num, op.start_time, seg.name, e.name, area.name
    ORDER BY op.start_time
$$) AS (coil agtype, start agtype, segment agtype, equipment agtype, area agtype);

-- 5. Прямая генеалогия
SELECT * FROM cypher('production', $$
    MATCH (bad:MaterialLot {status: 'брак'})<-[:MATERIAL*]-(h:MaterialLot)-[:INSTANCE_OF]->(:MaterialDefinition)-[:MEMBER_OF]->(:MaterialClass {code: 'STEEL'}),
          (h)-[:MATERIAL*]->(c:MaterialLot)-[:INSTANCE_OF]->(:MaterialDefinition)-[:MEMBER_OF]->(:MaterialClass {code: 'COIL'})
    RETURN h.num, c.num, c.status
$$) AS (heat agtype, coil agtype, status agtype);

-- 6. Рулоны за интервал с материнскими слябами и плавками
SELECT * FROM cypher('production', $$
    MATCH (c:MaterialLot)-[:INSTANCE_OF]->(:MaterialDefinition)-[:MEMBER_OF]->(:MaterialClass {code: 'COIL'}),
          (h:MaterialLot)-[:MATERIAL]->(:SegmentResponse)-[:MATERIAL]->(s:MaterialLot)-[:MATERIAL]->(:SegmentResponse)-[:MATERIAL]->(c)
    WHERE c.valid_from >= '2026-10-01T13:05' AND c.valid_from < '2026-10-01T13:25'
    RETURN c.num, c.valid_from, s.num, h.num
    ORDER BY c.valid_from
$$) AS (coil agtype, produced agtype, slab agtype, heat agtype);

-- 7. Число операций по агрегатам за интервал и выпущенные партии
SELECT * FROM cypher('production', $$
    MATCH (e:Equipment)<-[:EQUIPMENT]-(op:SegmentResponse)-[:MATERIAL]->(l:MaterialLot)
    WHERE op.start_time >= '2026-10-01T13:00' AND op.start_time < '2026-10-01T14:00'
    RETURN e.code, count(DISTINCT op), collect(l.num)
    ORDER BY e.code
$$) AS (equipment agtype, operations agtype, lots agtype);

-- 8. Длительность операций против нормы и отставание старта от плана в минутах
WITH ops AS (
    SELECT * FROM cypher('production', $$
        MATCH (seg:ProcessSegment)<-[:INSTANCE_OF]-(op:SegmentResponse)
        RETURN op.id, seg.norm_minutes, op.plan_start, op.start_time, op.end_time
    $$) AS (op agtype, norm agtype, plan_start agtype, start_time agtype, end_time agtype)
), t AS (
    SELECT op::text AS op, norm::text::int AS norm_min,
           btrim(plan_start::text, '"')::timestamp AS plan_start,
           btrim(start_time::text, '"')::timestamp AS start_time,
           btrim(end_time::text, '"')::timestamp AS end_time
    FROM ops
)
SELECT op, norm_min,
       extract(epoch FROM end_time - start_time)::int / 60 AS fact_min,
       extract(epoch FROM start_time - plan_start)::int / 60 AS start_delay_min
FROM t
WHERE extract(epoch FROM end_time - start_time) / 60 > norm_min OR start_time > plan_start
ORDER BY start_time;

-- 9. Рулоны с толщиной вне допуска по часам
SELECT * FROM cypher('production', $$
    MATCH (c:MaterialLot)-[:INSTANCE_OF]->(d:MaterialDefinition)
    WHERE abs(c.thickness - d.thickness) > d.tol
    RETURN substring(c.valid_from, 0, 13) AS hour, count(c), collect(c.num)
    ORDER BY hour
$$) AS (hour agtype, deviations agtype, coils agtype);

-- 10. Плавки с углеродом выше нормы по часам
SELECT * FROM cypher('production', $$
    MATCH (h:MaterialLot)-[:INSTANCE_OF]->(d:MaterialDefinition)
    WHERE h.c > d.c_max
    RETURN substring(h.valid_from, 0, 13) AS hour, count(h), collect(h.num)
    ORDER BY hour
$$) AS (hour agtype, deviations agtype, heats agtype);

-- 11. Доли полос в материнском рулоне
SELECT * FROM cypher('production', $$
    MATCH (c:MaterialLot {num: 'Р-60311'})-[:MATERIAL]->(:SegmentResponse)-[m:MATERIAL]->(s:MaterialLot)
    RETURN s.num, m.qty, round(1000 * m.qty / c.qty) / 1000
    ORDER BY s.num
$$) AS (strip agtype, tons agtype, share agtype);

-- 12. Оборудование, введённое после мая 2026 года
SELECT * FROM cypher('production', $$
    MATCH (e:Equipment) WHERE e.valid_from >= '2026-05'
    RETURN e.code, e.name, e.valid_from ORDER BY e.valid_from, e.code
$$) AS (code agtype, name agtype, installed agtype);
