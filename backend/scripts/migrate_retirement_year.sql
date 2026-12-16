-- Adds the user's planned retirement year to an existing database. Safe to
-- run more than once.
ALTER TABLE users ADD COLUMN IF NOT EXISTS retirement_year INT;
