BEGIN;
SELECT pg_advisory_xact_lock(7123501);
CREATE SCHEMA IF NOT EXISTS ratings;

CREATE TABLE IF NOT EXISTS ratings.votes (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    movie_id BIGINT NOT NULL,
    score INTEGER NOT NULL CHECK (score BETWEEN 1 AND 5),
    UNIQUE (user_id, movie_id)
);
CREATE INDEX IF NOT EXISTS votes_movie_id ON ratings.votes(movie_id, user_id);

CREATE TABLE IF NOT EXISTS ratings.outbox (
    event_id BIGINT PRIMARY KEY REFERENCES ratings.votes(id),
    movie_id BIGINT NOT NULL,
    score INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS ratings.migrations (name TEXT PRIMARY KEY);

-- Однократное обновление существующей базы и загрузка демонстрационных данных.
DO $migration$
BEGIN
    INSERT INTO ratings.migrations VALUES ('movie_delete_cascade') ON CONFLICT DO NOTHING;
    IF NOT FOUND THEN
        RETURN;
    END IF;

    ALTER TABLE ratings.outbox
        DROP CONSTRAINT IF EXISTS outbox_event_id_fkey,
        ADD CONSTRAINT outbox_event_id_fkey FOREIGN KEY (event_id)
            REFERENCES ratings.votes(id) ON DELETE CASCADE;
    ALTER TABLE ratings.votes ADD CONSTRAINT votes_movie_id_fkey
        FOREIGN KEY (movie_id) REFERENCES catalog.movies(id) ON DELETE CASCADE;

    INSERT INTO ratings.votes (user_id, movie_id, score) SELECT 3, id, 4 FROM catalog.movies WHERE id=7 AND NOT deleted
    ON CONFLICT (user_id, movie_id) DO NOTHING;
END;
$migration$;
COMMIT;
