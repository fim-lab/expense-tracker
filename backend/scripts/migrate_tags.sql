-- Adds the tags table and turns the old free-text transaction tags into tag
-- records: afterwards transactions.tags holds a JSONB list of tag ids. Safe to
-- run more than once.
CREATE TABLE IF NOT EXISTS tags (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    color TEXT NOT NULL DEFAULT '#64748b',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, name)
);

CREATE INDEX IF NOT EXISTS idx_tags_user_id ON tags(user_id);

-- One tag per distinct old text tag of each user.
INSERT INTO tags (user_id, name)
SELECT DISTINCT t.user_id, btrim(e.value #>> '{}')
FROM transactions t
CROSS JOIN LATERAL jsonb_array_elements(CASE WHEN jsonb_typeof(t.tags) = 'array' THEN t.tags ELSE '[]'::jsonb END) e
WHERE jsonb_typeof(e.value) = 'string' AND btrim(e.value #>> '{}') <> ''
ON CONFLICT (user_id, name) DO NOTHING;

-- Replace the text tags by the ids of those tags; ids already there stay.
UPDATE transactions t
SET tags = COALESCE((
    SELECT jsonb_agg(DISTINCT COALESCE(to_jsonb(g.id), x.e))
    FROM jsonb_array_elements(CASE WHEN jsonb_typeof(t.tags) = 'array' THEN t.tags ELSE '[]'::jsonb END) AS x(e)
    LEFT JOIN tags g ON jsonb_typeof(x.e) = 'string' AND g.user_id = t.user_id AND g.name = btrim(x.e #>> '{}')
    WHERE jsonb_typeof(x.e) = 'number' OR g.id IS NOT NULL
), '[]'::jsonb)
WHERE t.tags IS NULL OR jsonb_typeof(t.tags) <> 'array'
   OR EXISTS (SELECT 1 FROM jsonb_array_elements(t.tags) e WHERE jsonb_typeof(e) <> 'number');

CREATE INDEX IF NOT EXISTS idx_transactions_tags ON transactions USING GIN (tags);
