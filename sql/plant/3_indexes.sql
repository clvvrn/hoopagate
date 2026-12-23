LOAD 'age';
SET search_path = ag_catalog, "$user", public;

-- Свойства вершин
CREATE INDEX IF NOT EXISTS plant_shop_props_gin ON plant."Shop" USING gin (properties);
CREATE INDEX IF NOT EXISTS plant_section_props_gin ON plant."Section" USING gin (properties);
CREATE INDEX IF NOT EXISTS plant_unit_props_gin ON plant."Unit" USING gin (properties);
CREATE INDEX IF NOT EXISTS plant_workcenter_props_gin ON plant."WorkCenter" USING gin (properties);
CREATE INDEX IF NOT EXISTS plant_heat_props_gin ON plant."Heat" USING gin (properties);
CREATE INDEX IF NOT EXISTS plant_billet_props_gin ON plant."Billet" USING gin (properties);
CREATE INDEX IF NOT EXISTS plant_sheet_props_gin ON plant."Sheet" USING gin (properties);
CREATE INDEX IF NOT EXISTS plant_coil_props_gin ON plant."Coil" USING gin (properties);

-- Начало и конец ребра
CREATE INDEX IF NOT EXISTS plant_includes_start_idx ON plant."INCLUDES" (start_id);
CREATE INDEX IF NOT EXISTS plant_includes_end_idx ON plant."INCLUDES" (end_id);
CREATE INDEX IF NOT EXISTS plant_source_of_start_idx ON plant."SOURCE_OF" (start_id);
CREATE INDEX IF NOT EXISTS plant_source_of_end_idx ON plant."SOURCE_OF" (end_id);
CREATE INDEX IF NOT EXISTS plant_processed_at_start_idx ON plant."PROCESSED_AT" (start_id);
CREATE INDEX IF NOT EXISTS plant_processed_at_end_idx ON plant."PROCESSED_AT" (end_id);

ANALYZE;
