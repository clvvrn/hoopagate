-- Данные графа production

LOAD 'age';
SET search_path = ag_catalog, "$user", public;

-- 1. Оборудование и время ввода в эксплуатацию
SELECT * FROM cypher('production', $$
    CREATE (site:Equipment {code: 'SITE', name: 'Комбинат', level: 'Site', valid_from: '2026-01-01'}),
           (:Equipment {code: 'ENT', name: 'Металлургическая компания', level: 'Enterprise', valid_from: '2026-01-01'})-[:CONTAINS]->(site),
           (site)-[:CONTAINS]->(kkc:Equipment {code: 'KKC', name: 'ККЦ', level: 'Area', valid_from: '2026-02-01'}),
           (site)-[:CONTAINS]->(lpc:Equipment {code: 'LPC', name: 'ЛПЦ', level: 'Area', valid_from: '2026-03-01'}),
           (kkc)-[:CONTAINS]->(:Equipment {code: 'CONV-1', name: 'Конвертер №1', level: 'WorkCenter', valid_from: '2026-02-01'}),
           (kkc)-[:CONTAINS]->(:Equipment {code: 'CONV-2', name: 'Конвертер №2', level: 'WorkCenter', valid_from: '2026-04-01'}),
           (kkc)-[:CONTAINS]->(ccm:Equipment {code: 'CCM-1', name: 'МНЛЗ-1', level: 'WorkCenter', valid_from: '2026-02-01'}),
           (ccm)-[:CONTAINS]->(:Equipment {code: 'CCM-1-S1', name: 'Ручей 1', level: 'WorkUnit', valid_from: '2026-02-01'}),
           (ccm)-[:CONTAINS]->(:Equipment {code: 'CCM-1-S2', name: 'Ручей 2', level: 'WorkUnit', valid_from: '2026-02-01'}),
           (lpc)-[:CONTAINS]->(hsm:Equipment {code: 'HSM', name: 'Стан 2000', level: 'WorkCenter', valid_from: '2026-03-01'}),
           (hsm)-[:CONTAINS]->(:Equipment {code: 'HSM-R', name: 'Черновая группа клетей', level: 'WorkUnit', valid_from: '2026-03-01'}),
           (hsm)-[:CONTAINS]->(:Equipment {code: 'HSM-F', name: 'Чистовая группа клетей', level: 'WorkUnit', valid_from: '2026-03-01'}),
           (hsm)-[:CONTAINS]->(:Equipment {code: 'DC-1', name: 'Моталка №1', level: 'WorkUnit', valid_from: '2026-03-01'}),
           (hsm)-[:CONTAINS]->(:Equipment {code: 'DC-2', name: 'Моталка №2', level: 'WorkUnit', valid_from: '2026-08-15'}),
           (lpc)-[:CONTAINS]->(:Equipment {code: 'SLT', name: 'Агрегат продольной резки', level: 'WorkCenter', valid_from: '2026-06-01'})
$$) AS (v agtype);

-- 2. Материалы
SELECT * FROM cypher('production', $$
    CREATE (steel:MaterialClass {code: 'STEEL', name: 'Сталь жидкая', valid_from: '2026-01-01'}),
           (slab:MaterialClass {code: 'SLAB', name: 'Сляб', valid_from: '2026-01-01'}),
           (coil:MaterialClass {code: 'COIL', name: 'Рулон горячекатаный', valid_from: '2026-01-01'}),
           (strip:MaterialClass {code: 'STRIP', name: 'Рулон после продольной резки', valid_from: '2026-06-01'}),
           (:MaterialDefinition {code: 'STEEL-09G2S', name: 'Сталь 09Г2С', grade: '09Г2С', c_max: 0.12, valid_from: '2026-01-01'})-[:MEMBER_OF]->(steel),
           (:MaterialDefinition {code: 'STEEL-08PS', name: 'Сталь 08пс', grade: '08пс', c_max: 0.11, valid_from: '2026-01-01'})-[:MEMBER_OF]->(steel),
           (:MaterialDefinition {code: 'SLAB-09G2S', name: 'Сляб 250×1500 09Г2С', grade: '09Г2С', valid_from: '2026-01-01'})-[:MEMBER_OF]->(slab),
           (:MaterialDefinition {code: 'SLAB-08PS', name: 'Сляб 250×1250 08пс', grade: '08пс', valid_from: '2026-01-01'})-[:MEMBER_OF]->(slab),
           (:MaterialDefinition {code: 'COIL-09G2S', name: 'Рулон 4,0×1500 09Г2С', grade: '09Г2С', thickness: 4.0, tol: 0.1, valid_from: '2026-03-01'})-[:MEMBER_OF]->(coil),
           (:MaterialDefinition {code: 'COIL-08PS', name: 'Рулон 2,5×1250 08пс', grade: '08пс', thickness: 2.5, tol: 0.1, valid_from: '2026-03-01'})-[:MEMBER_OF]->(coil),
           (:MaterialDefinition {code: 'STRIP-09G2S', name: 'Рулон 4,0×750 09Г2С', grade: '09Г2С', thickness: 4.0, tol: 0.1, valid_from: '2026-06-01'})-[:MEMBER_OF]->(strip)
$$) AS (v agtype);

-- 3. Сегменты процесса
SELECT * FROM cypher('production', $$
    MATCH (steel:MaterialClass {code: 'STEEL'}), (slab:MaterialClass {code: 'SLAB'}),
          (coil:MaterialClass {code: 'COIL'}), (strip:MaterialClass {code: 'STRIP'}),
          (conv1:Equipment {code: 'CONV-1'}), (conv2:Equipment {code: 'CONV-2'}),
          (ccm:Equipment {code: 'CCM-1'}), (hsm:Equipment {code: 'HSM'}), (slt:Equipment {code: 'SLT'})
    CREATE (melt:ProcessSegment {code: 'MELT', name: 'Выплавка', norm_minutes: 45, valid_from: '2026-01-01'})-[:NEXT]->
           (cast:ProcessSegment {code: 'CAST', name: 'Разливка', norm_minutes: 50, valid_from: '2026-01-01'})-[:NEXT]->
           (roll:ProcessSegment {code: 'ROLL', name: 'Горячая прокатка', norm_minutes: 4, valid_from: '2026-03-01'})-[:NEXT]->
           (slit:ProcessSegment {code: 'SLIT', name: 'Продольная резка', norm_minutes: 3, valid_from: '2026-06-01'}),
           (melt)-[:MATERIAL]->(steel)-[:MATERIAL]->(cast)-[:MATERIAL]->(slab)-[:MATERIAL]->(roll)-[:MATERIAL]->(coil)-[:MATERIAL]->(slit)-[:MATERIAL]->(strip),
           (melt)-[:EQUIPMENT]->(conv1), (melt)-[:EQUIPMENT]->(conv2),
           (cast)-[:EQUIPMENT]->(ccm), (roll)-[:EQUIPMENT]->(hsm), (slit)-[:EQUIPMENT]->(slt)
$$) AS (v agtype);

-- 4. Выплавка
SELECT * FROM cypher('production', $$
    UNWIND [
        {num: 'П-1157', qty: 50.0, def: 'STEEL-09G2S', eq: 'CONV-1', c: 0.10, plan_start: '2026-10-01T08:00', plan_end: '2026-10-01T08:45', start_time: '2026-10-01T08:00', end_time: '2026-10-01T08:45'},
        {num: 'П-1158', qty: 50.0, def: 'STEEL-09G2S', eq: 'CONV-2', c: 0.11, plan_start: '2026-10-01T09:05', plan_end: '2026-10-01T09:50', start_time: '2026-10-01T09:10', end_time: '2026-10-01T09:52'},
        {num: 'П-1159', qty: 41.5, def: 'STEEL-08PS',  eq: 'CONV-1', c: 0.12, plan_start: '2026-10-01T10:00', plan_end: '2026-10-01T10:45', start_time: '2026-10-01T10:05', end_time: '2026-10-01T10:48'}
    ] AS r
    MATCH (seg:ProcessSegment {code: 'MELT'}), (d:MaterialDefinition {code: r.def}), (e:Equipment {code: r.eq})
    CREATE (seg)<-[:INSTANCE_OF]-(op:SegmentResponse {id: 'MELT-' + r.num, plan_start: r.plan_start, plan_end: r.plan_end, start_time: r.start_time, end_time: r.end_time})-[:EQUIPMENT]->(e),
           (op)-[:MATERIAL {qty: r.qty}]->(:MaterialLot {num: r.num, qty: r.qty, uom: 'т', status: 'годен', c: r.c, valid_from: r.end_time})-[:INSTANCE_OF]->(d)
$$) AS (v agtype);

-- 5. Разливка
SELECT * FROM cypher('production', $$
    UNWIND [
        {heat: 'П-1157', def: 'SLAB-09G2S', plan_start: '2026-10-01T09:00', plan_end: '2026-10-01T09:50', start_time: '2026-10-01T09:00', end_time: '2026-10-01T09:50',
         slabs: [{num: 'С-48213', qty: 24.6}, {num: 'С-48214', qty: 24.9}]},
        {heat: 'П-1158', def: 'SLAB-09G2S', plan_start: '2026-10-01T10:00', plan_end: '2026-10-01T10:50', start_time: '2026-10-01T10:05', end_time: '2026-10-01T10:55',
         slabs: [{num: 'С-48215', qty: 24.7}, {num: 'С-48216', qty: 24.8}]},
        {heat: 'П-1159', def: 'SLAB-08PS',  plan_start: '2026-10-01T11:00', plan_end: '2026-10-01T11:50', start_time: '2026-10-01T11:00', end_time: '2026-10-01T11:50',
         slabs: [{num: 'С-48217', qty: 20.4}, {num: 'С-48218', qty: 20.6}]}
    ] AS r
    MATCH (seg:ProcessSegment {code: 'CAST'}), (e:Equipment {code: 'CCM-1'}),
          (h:MaterialLot {num: r.heat}), (d:MaterialDefinition {code: r.def})
    CREATE (h)-[:MATERIAL {qty: h.qty}]->(op:SegmentResponse {id: 'CAST-' + r.heat, plan_start: r.plan_start, plan_end: r.plan_end, start_time: r.start_time, end_time: r.end_time})-[:INSTANCE_OF]->(seg),
           (op)-[:EQUIPMENT]->(e)
    WITH op, d, r
    UNWIND r.slabs AS sl
    CREATE (op)-[:MATERIAL {qty: sl.qty}]->(:MaterialLot {num: sl.num, qty: sl.qty, uom: 'т', status: 'годен', valid_from: r.end_time})-[:INSTANCE_OF]->(d)
$$) AS (v agtype);

-- 6. Прокатка
SELECT * FROM cypher('production', $$
    UNWIND [
        {slab: 'С-48213', coil: 'Р-60311', def: 'COIL-09G2S', eq: 'DC-1', qty: 24.1, thickness: 4.02, status: 'годен',
         plan_start: '2026-10-01T13:00', plan_end: '2026-10-01T13:04', start_time: '2026-10-01T13:00', end_time: '2026-10-01T13:04'},
        {slab: 'С-48214', coil: 'Р-60312', def: 'COIL-09G2S', eq: 'DC-2', qty: 24.4, thickness: 4.18, status: 'брак',
         plan_start: '2026-10-01T13:05', plan_end: '2026-10-01T13:09', start_time: '2026-10-01T13:05', end_time: '2026-10-01T13:09'},
        {slab: 'С-48215', coil: 'Р-60313', def: 'COIL-09G2S', eq: 'DC-1', qty: 24.2, thickness: 3.97, status: 'годен',
         plan_start: '2026-10-01T13:10', plan_end: '2026-10-01T13:14', start_time: '2026-10-01T13:10', end_time: '2026-10-01T13:14'},
        {slab: 'С-48216', coil: 'Р-60314', def: 'COIL-09G2S', eq: 'DC-2', qty: 24.3, thickness: 4.05, status: 'годен',
         plan_start: '2026-10-01T13:15', plan_end: '2026-10-01T13:19', start_time: '2026-10-01T13:17', end_time: '2026-10-01T13:23'},
        {slab: 'С-48217', coil: 'Р-60315', def: 'COIL-08PS',  eq: 'DC-1', qty: 20.0, thickness: 2.52, status: 'годен',
         plan_start: '2026-10-01T13:20', plan_end: '2026-10-01T13:24', start_time: '2026-10-01T13:20', end_time: '2026-10-01T13:24'},
        {slab: 'С-48218', coil: 'Р-60316', def: 'COIL-08PS',  eq: 'DC-2', qty: 20.2, thickness: 2.55, status: 'годен',
         plan_start: '2026-10-01T13:25', plan_end: '2026-10-01T13:29', start_time: '2026-10-01T13:25', end_time: '2026-10-01T13:29'}
    ] AS r
    MATCH (seg:ProcessSegment {code: 'ROLL'}), (s:MaterialLot {num: r.slab}),
          (d:MaterialDefinition {code: r.def}), (e:Equipment {code: r.eq})
    CREATE (s)-[:MATERIAL {qty: s.qty}]->(op:SegmentResponse {id: 'ROLL-' + r.coil, plan_start: r.plan_start, plan_end: r.plan_end, start_time: r.start_time, end_time: r.end_time})-[:INSTANCE_OF]->(seg),
           (op)-[:EQUIPMENT]->(e),
           (op)-[:MATERIAL {qty: r.qty}]->(:MaterialLot {num: r.coil, qty: r.qty, uom: 'т', status: r.status, thickness: r.thickness, valid_from: r.end_time})-[:INSTANCE_OF]->(d)
$$) AS (v agtype);

-- 7. Продольная резка
SELECT * FROM cypher('production', $$
    MATCH (seg:ProcessSegment {code: 'SLIT'}), (e:Equipment {code: 'SLT'}),
          (c:MaterialLot {num: 'Р-60311'}), (d:MaterialDefinition {code: 'STRIP-09G2S'})
    CREATE (c)-[:MATERIAL {qty: c.qty}]->(op:SegmentResponse {id: 'SLIT-Р-60311', plan_start: '2026-10-01T14:00', plan_end: '2026-10-01T14:03',
                                                                start_time: '2026-10-01T14:02', end_time: '2026-10-01T14:06'})-[:INSTANCE_OF]->(seg),
           (op)-[:EQUIPMENT]->(e),
           (op)-[:MATERIAL {qty: 12.0}]->(:MaterialLot {num: 'Р-60311-1', qty: 12.0, uom: 'т', status: 'годен', thickness: 4.02, valid_from: '2026-10-01T14:06'})-[:INSTANCE_OF]->(d),
           (op)-[:MATERIAL {qty: 12.0}]->(:MaterialLot {num: 'Р-60311-2', qty: 12.0, uom: 'т', status: 'годен', thickness: 4.02, valid_from: '2026-10-01T14:06'})-[:INSTANCE_OF]->(d)
$$) AS (v agtype);
