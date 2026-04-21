-- +goose Up
-- +goose StatementBegin

ALTER TABLE IF EXISTS malls DROP COLUMN IF EXISTS name;
ALTER TABLE IF EXISTS activities DROP COLUMN IF EXISTS name;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE IF EXISTS malls ADD COLUMN IF NOT EXISTS name VARCHAR(255);
UPDATE malls
SET name = mt.value
FROM mall_translations mt
WHERE mt.mall_id = malls.id
  AND mt.field = 'name'
  AND mt.lang = 'en'
  AND malls.name IS NULL;
ALTER TABLE malls ALTER COLUMN name SET NOT NULL;

ALTER TABLE IF EXISTS activities ADD COLUMN IF NOT EXISTS name VARCHAR(255);
UPDATE activities
SET name = at.value
FROM activity_translations at
WHERE at.activity_id = activities.id
  AND at.field = 'name'
  AND at.lang = 'en'
  AND activities.name IS NULL;
ALTER TABLE activities ALTER COLUMN name SET NOT NULL;

-- +goose StatementEnd
