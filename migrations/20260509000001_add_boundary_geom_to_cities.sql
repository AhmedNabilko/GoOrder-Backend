-- +goose Up

CREATE EXTENSION IF NOT EXISTS postgis;

ALTER TABLE cities
    ADD COLUMN IF NOT EXISTS boundary_geom geometry(Polygon, 4326);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION sync_city_boundary_geom_from_polygon()
RETURNS TRIGGER AS $$
DECLARE
    ring jsonb;
BEGIN
    IF NEW.boundary_polygon IS NULL
       OR jsonb_typeof(NEW.boundary_polygon) <> 'array'
       OR jsonb_array_length(NEW.boundary_polygon) < 3 THEN
        NEW.boundary_geom := NULL;
        RETURN NEW;
    END IF;

    WITH ordered_points AS (
        SELECT jsonb_agg(
            jsonb_build_array((point->>'lng')::double precision, (point->>'lat')::double precision)
            ORDER BY ord
        ) AS coords
        FROM jsonb_array_elements(NEW.boundary_polygon) WITH ORDINALITY AS points(point, ord)
    )
    SELECT CASE
        WHEN coords->0 = coords->(jsonb_array_length(coords) - 1) THEN coords
        ELSE coords || jsonb_build_array(coords->0)
    END
    INTO ring
    FROM ordered_points;

    NEW.boundary_geom := ST_SetSRID(
        ST_GeomFromGeoJSON(
            jsonb_build_object(
                'type', 'Polygon',
                'coordinates', jsonb_build_array(ring)
            )::text
        ),
        4326
    );

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS trg_cities_sync_boundary_geom ON cities;
CREATE TRIGGER trg_cities_sync_boundary_geom
BEFORE INSERT OR UPDATE OF boundary_polygon ON cities
FOR EACH ROW EXECUTE FUNCTION sync_city_boundary_geom_from_polygon();

UPDATE cities
SET boundary_polygon = boundary_polygon
WHERE boundary_polygon IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_cities_boundary_geom
    ON cities USING GIST (boundary_geom)
    WHERE boundary_geom IS NOT NULL AND deleted_at IS NULL;

-- +goose Down

DROP INDEX IF EXISTS idx_cities_boundary_geom;
DROP TRIGGER IF EXISTS trg_cities_sync_boundary_geom ON cities;
DROP FUNCTION IF EXISTS sync_city_boundary_geom_from_polygon();
ALTER TABLE cities DROP COLUMN IF EXISTS boundary_geom;