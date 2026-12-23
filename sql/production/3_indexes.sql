LOAD 'age';
SET search_path = ag_catalog, "$user", public;

-- Свойства вершин
CREATE INDEX IF NOT EXISTS equipment_props_gin ON production."Equipment" USING gin (properties);
CREATE INDEX IF NOT EXISTS materialclass_props_gin ON production."MaterialClass" USING gin (properties);
CREATE INDEX IF NOT EXISTS materialdefinition_props_gin ON production."MaterialDefinition" USING gin (properties);
CREATE INDEX IF NOT EXISTS materiallot_props_gin ON production."MaterialLot" USING gin (properties);
CREATE INDEX IF NOT EXISTS processsegment_props_gin ON production."ProcessSegment" USING gin (properties);
CREATE INDEX IF NOT EXISTS segmentresponse_props_gin ON production."SegmentResponse" USING gin (properties);

-- Начало и конец ребра
CREATE INDEX IF NOT EXISTS contains_start_idx ON production."CONTAINS" (start_id);
CREATE INDEX IF NOT EXISTS contains_end_idx ON production."CONTAINS" (end_id);
CREATE INDEX IF NOT EXISTS member_of_start_idx ON production."MEMBER_OF" (start_id);
CREATE INDEX IF NOT EXISTS member_of_end_idx ON production."MEMBER_OF" (end_id);
CREATE INDEX IF NOT EXISTS instance_of_start_idx ON production."INSTANCE_OF" (start_id);
CREATE INDEX IF NOT EXISTS instance_of_end_idx ON production."INSTANCE_OF" (end_id);
CREATE INDEX IF NOT EXISTS next_start_idx ON production."NEXT" (start_id);
CREATE INDEX IF NOT EXISTS next_end_idx ON production."NEXT" (end_id);
CREATE INDEX IF NOT EXISTS material_start_idx ON production."MATERIAL" (start_id);
CREATE INDEX IF NOT EXISTS material_end_idx ON production."MATERIAL" (end_id);
CREATE INDEX IF NOT EXISTS equipment_start_idx ON production."EQUIPMENT" (start_id);
CREATE INDEX IF NOT EXISTS equipment_end_idx ON production."EQUIPMENT" (end_id);

ANALYZE;
