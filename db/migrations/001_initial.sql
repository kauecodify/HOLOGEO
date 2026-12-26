CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE TABLE IF NOT EXISTS ais_readings (
    mmsi varchar(9) NOT NULL,
    name text NOT NULL DEFAULT '',
    latitude double precision NOT NULL,
    longitude double precision NOT NULL,
    observed_at timestamptz NOT NULL,
    sog double precision NOT NULL DEFAULT 0,
    cog double precision NOT NULL DEFAULT 0,
    heading double precision NOT NULL DEFAULT 0,
    source varchar(32) NOT NULL,
    confidence double precision NOT NULL,
    latency_ms integer NOT NULL DEFAULT 0,
    raw_payload text NOT NULL DEFAULT '',
    simulated boolean NOT NULL DEFAULT false,
    location geometry(Point, 4326)
);

SELECT create_hypertable('ais_readings', 'observed_at', if_not_exists => TRUE);

CREATE INDEX IF NOT EXISTS ais_readings_mmsi_observed_at_idx ON ais_readings (mmsi, observed_at DESC);
CREATE INDEX IF NOT EXISTS ais_readings_location_idx ON ais_readings USING gist (location);

CREATE TABLE IF NOT EXISTS vessels_active (
    mmsi varchar(9) PRIMARY KEY,
    name text NOT NULL DEFAULT '',
    latitude double precision NOT NULL,
    longitude double precision NOT NULL,
    observed_at timestamptz NOT NULL,
    sog double precision NOT NULL DEFAULT 0,
    cog double precision NOT NULL DEFAULT 0,
    heading double precision NOT NULL DEFAULT 0,
    source varchar(32) NOT NULL,
    confidence double precision NOT NULL,
    latency_ms integer NOT NULL DEFAULT 0,
    raw_payload text NOT NULL DEFAULT '',
    simulated boolean NOT NULL DEFAULT false,
    location geometry(Point, 4326)
);

CREATE INDEX IF NOT EXISTS vessels_active_location_idx ON vessels_active USING gist (location);

CREATE TABLE IF NOT EXISTS satellite_tles (
    name text PRIMARY KEY,
    norad_id integer NOT NULL,
    source varchar(32) NOT NULL,
    tle_line1 text NOT NULL,
    tle_line2 text NOT NULL,
    simulated boolean NOT NULL DEFAULT true,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS snapshots (
    sequence bigint PRIMARY KEY,
    generated_at timestamptz NOT NULL,
    rate_hz integer NOT NULL,
    link_status varchar(16) NOT NULL,
    payload jsonb NOT NULL
);
