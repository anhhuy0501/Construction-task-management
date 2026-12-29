-- Run only on a disposable demo database. Each run creates a fresh project.
WITH credentials AS (
    SELECT gen_random_uuid()::text AS manager_token, gen_random_uuid()::text AS crew_token
), project AS (
    INSERT INTO projects(name) VALUES ('Building A') RETURNING id
), manager AS (
    INSERT INTO users(name, token_digest)
    SELECT 'Site manager', sha256(convert_to(manager_token, 'UTF8')) FROM credentials RETURNING id
), crew AS (
    INSERT INTO users(name, token_digest)
    SELECT 'Installer', sha256(convert_to(crew_token, 'UTF8')) FROM credentials RETURNING id
), members AS (
    INSERT INTO memberships(project_id, user_id, role)
    SELECT project.id, manager.id, 'manager' FROM project, manager
    UNION ALL
    SELECT project.id, crew.id, 'crew' FROM project, crew
)
SELECT manager_token, crew_token, crew.id AS crew_id FROM credentials, crew;
