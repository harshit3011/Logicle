-- Runs once when the local Postgres volume is first created: a separate database for
-- integration tests (they drop and recreate tables, so never point them at the dev DB).
CREATE DATABASE logicle_test OWNER logicle;
