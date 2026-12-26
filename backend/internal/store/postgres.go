package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"

	"hologeo/internal/model"
)

type Postgres struct {
	db *sql.DB
}

func NewPostgres(ctx context.Context, databaseURL string) (*Postgres, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	pingContext, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingContext); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	return &Postgres{db: db}, nil
}

func (p *Postgres) Ingest(ctx context.Context, vessel model.Vessel) error {
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `
		INSERT INTO ais_readings
			(mmsi, name, latitude, longitude, observed_at, sog, cog, heading, source, confidence, latency_ms, raw_payload, simulated, location)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, ST_SetSRID(ST_MakePoint($4, $3), 4326))`,
		vessel.MMSI, vessel.Name, vessel.Latitude, vessel.Longitude, vessel.TimestampUTC, vessel.SOG, vessel.COG,
		vessel.Heading, string(vessel.Source), vessel.Confidence, vessel.LatencyMS, vessel.RawPayload, vessel.Simulated)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO vessels_active
			(mmsi, name, latitude, longitude, observed_at, sog, cog, heading, source, confidence, latency_ms, raw_payload, simulated, location)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, ST_SetSRID(ST_MakePoint($4, $3), 4326))
		ON CONFLICT (mmsi) DO UPDATE SET
			name = EXCLUDED.name,
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude,
			observed_at = EXCLUDED.observed_at,
			sog = EXCLUDED.sog,
			cog = EXCLUDED.cog,
			heading = EXCLUDED.heading,
			source = EXCLUDED.source,
			confidence = EXCLUDED.confidence,
			latency_ms = EXCLUDED.latency_ms,
			raw_payload = EXCLUDED.raw_payload,
			simulated = EXCLUDED.simulated,
			location = EXCLUDED.location
		WHERE
			EXCLUDED.observed_at > vessels_active.observed_at OR
			(EXCLUDED.observed_at = vessels_active.observed_at AND (
				EXCLUDED.latency_ms < vessels_active.latency_ms OR
				(EXCLUDED.latency_ms = vessels_active.latency_ms AND EXCLUDED.confidence > vessels_active.confidence) OR
				(EXCLUDED.latency_ms = vessels_active.latency_ms AND EXCLUDED.confidence = vessels_active.confidence AND
					EXCLUDED.source IN ('BR_SGDC', 'INPE_CBERS', 'COASTAL_SDR') AND
					vessels_active.source NOT IN ('BR_SGDC', 'INPE_CBERS', 'COASTAL_SDR'))
			))`,
		vessel.MMSI, vessel.Name, vessel.Latitude, vessel.Longitude, vessel.TimestampUTC, vessel.SOG, vessel.COG,
		vessel.Heading, string(vessel.Source), vessel.Confidence, vessel.LatencyMS, vessel.RawPayload, vessel.Simulated)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (p *Postgres) Active(ctx context.Context) ([]model.Vessel, error) {
	rows, err := p.db.QueryContext(ctx, vesselSelect+" ORDER BY mmsi")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanVessels(rows)
}

func (p *Postgres) History(ctx context.Context, mmsi string) ([]model.Vessel, error) {
	rows, err := p.db.QueryContext(ctx, `SELECT
		mmsi, name, latitude, longitude, observed_at, sog, cog, heading, source, confidence, latency_ms, raw_payload, simulated
		FROM ais_readings WHERE mmsi = $1 ORDER BY observed_at`, mmsi)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanVessels(rows)
}

func (p *Postgres) Close() error {
	return p.db.Close()
}

const vesselSelect = `SELECT
	mmsi, name, latitude, longitude, observed_at, sog, cog, heading, source, confidence, latency_ms, raw_payload, simulated
	FROM vessels_active`

func scanVessels(rows *sql.Rows) ([]model.Vessel, error) {
	result := make([]model.Vessel, 0)
	for rows.Next() {
		var vessel model.Vessel
		var source string
		if err := rows.Scan(&vessel.MMSI, &vessel.Name, &vessel.Latitude, &vessel.Longitude, &vessel.TimestampUTC,
			&vessel.SOG, &vessel.COG, &vessel.Heading, &source, &vessel.Confidence, &vessel.LatencyMS,
			&vessel.RawPayload, &vessel.Simulated); err != nil {
			return nil, err
		}
		vessel.Source = model.Source(source)
		vessel.TimestampUTC = vessel.TimestampUTC.UTC()
		result = append(result, vessel)
	}
	return result, rows.Err()
}
