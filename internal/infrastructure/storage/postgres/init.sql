CREATE TABLE IF NOT EXISTS links (
    short VARCHAR(10) PRIMARY KEY,
    original TEXT NOT NULL UNIQUE
);

CREATE INDEX IF NOT EXISTS idx_links_original
    ON links(original);
