-- +goose Up
-- +goose StatementBegin

CREATE TABLE member_groups (
  id UUID NOT NULL,
  metadata JSONB,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  PRIMARY KEY(id)
);

CREATE TABLE members (
  id UUID NOT NULL,
  group_id UUID NOT NULL REFERENCES member_groups(id) ON DELETE CASCADE,
  metadata JSONB,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMPTZ,
  PRIMARY KEY(id),
  UNIQUE(id, group_id)
);

CREATE INDEX IF NOT EXISTS idx_members_group_id ON members (group_id, id);

CREATE TABLE pings (
  member_id UUID NOT NULL,
  group_id UUID NOT NULL,
  lat DOUBLE PRECISION NOT NULL CHECK (lat >= -90 AND lat <= 90),
  lng DOUBLE PRECISION NOT NULL CHECK (lng >= -180 AND lng <= 180),
  metadata JSONB,
  received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (group_id, member_id, received_at),

  CONSTRAINT fk_pings_group  FOREIGN KEY (group_id) REFERENCES member_groups(id) ON DELETE CASCADE,
  CONSTRAINT fk_pings_member FOREIGN KEY (member_id, group_id) REFERENCES members(id, group_id) ON DELETE CASCADE
);

SELECT create_hypertable(
  'pings',
  'received_at',
  chunk_time_interval    => INTERVAL '6 hours',
  create_default_indexes => false
);

CREATE INDEX IF NOT EXISTS idx_pings_group_ts ON pings (group_id, received_at, member_id);

ALTER TABLE pings SET (
  timescaledb.compress,
  timescaledb.compress_segmentby = 'member_id,group_id',
  timescaledb.compress_orderby   = 'received_at DESC'
);

SELECT add_compression_policy('pings', INTERVAL '2 days');
SELECT add_retention_policy('pings', INTERVAL '30 days');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_class WHERE relname = 'pings') THEN
    BEGIN
      PERFORM 1 FROM pg_extension WHERE extname = 'timescaledb';
      IF EXISTS (
        SELECT 1 FROM timescaledb_information.jobs j
        WHERE j.hypertable_name = 'pings' AND j.proc_name = 'policy_compression'
      ) THEN
        PERFORM remove_compression_policy('pings');
      END IF;
      IF EXISTS (
        SELECT 1 FROM timescaledb_information.jobs j
        WHERE j.hypertable_name = 'pings' AND j.proc_name = 'policy_retention'
      ) THEN
        PERFORM remove_retention_policy('pings');
      END IF;
    EXCEPTION WHEN undefined_table OR undefined_function THEN
      NULL;
    END;
  END IF;
END$$;

DROP INDEX IF EXISTS idx_pings_group_ts;
DROP INDEX IF EXISTS idx_members_group_id;

DROP TABLE IF EXISTS pings;
DROP TABLE IF EXISTS members;
DROP TABLE IF EXISTS member_groups;
-- +goose StatementEnd
