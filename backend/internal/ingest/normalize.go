package ingest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"hologeo/internal/model"
)

const maxTimestampSkew = 5 * time.Minute

func Normalize(data []byte, now time.Time) (model.Vessel, error) {
	var fields map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&fields); err != nil {
		return model.Vessel{}, fmt.Errorf("invalid JSON payload: %w", err)
	}

	mmsi, err := stringField(fields, "mmsi")
	if err != nil {
		return model.Vessel{}, err
	}
	if len(mmsi) != 9 || strings.Trim(mmsi, "0123456789") != "" {
		return model.Vessel{}, fmt.Errorf("mmsi must contain exactly 9 digits")
	}

	latitude, err := floatField(fields, "latitude")
	if err != nil || latitude < -90 || latitude > 90 {
		return model.Vessel{}, fmt.Errorf("latitude must be between -90 and 90")
	}
	longitude, err := floatField(fields, "longitude")
	if err != nil || longitude < -180 || longitude > 180 {
		return model.Vessel{}, fmt.Errorf("longitude must be between -180 and 180")
	}

	rawTimestamp, ok := fields["timestamp_utc"]
	if !ok {
		rawTimestamp = fields["timestamp"]
	}
	timestamp, err := timeField(rawTimestamp)
	if err != nil {
		return model.Vessel{}, fmt.Errorf("timestamp_utc must be RFC3339 or Unix time")
	}
	if timestamp.Before(now.Add(-maxTimestampSkew)) || timestamp.After(now.Add(30*time.Second)) {
		return model.Vessel{}, fmt.Errorf("timestamp_utc is outside the ingestion window")
	}

	sourceValue, err := stringField(fields, "source")
	if err != nil {
		return model.Vessel{}, fmt.Errorf("source is required")
	}
	source := model.Source(sourceValue)
	if source != model.SourceBRSGDC && source != model.SourceINPE && source != model.SourceGlobalSAIS && source != model.SourceCoastalSDR {
		return model.Vessel{}, fmt.Errorf("unsupported source %q", sourceValue)
	}

	name, _ := stringField(fields, "name")
	if name == "" {
		name = "Vessel " + mmsi
	}
	confidence, err := optionalFloatField(fields, "confidence", 0.5)
	if err != nil || confidence < 0 || confidence > 1 {
		return model.Vessel{}, fmt.Errorf("confidence must be between 0 and 1")
	}
	latency, err := optionalIntField(fields, "latency_ms", 0)
	if err != nil || latency < 0 {
		return model.Vessel{}, fmt.Errorf("latency_ms must be a non-negative integer")
	}
	sog, err := optionalFloatField(fields, "sog", 0)
	if err != nil || sog < 0 {
		return model.Vessel{}, fmt.Errorf("sog must be non-negative")
	}
	cog, err := optionalFloatField(fields, "cog", 0)
	if err != nil {
		return model.Vessel{}, fmt.Errorf("cog must be numeric")
	}
	heading, err := optionalFloatField(fields, "heading", 0)
	if err != nil {
		return model.Vessel{}, fmt.Errorf("heading must be numeric")
	}

	rawPayload := string(data)
	if value, ok := fields["raw_payload"]; ok {
		switch typed := value.(type) {
		case string:
			rawPayload = typed
		default:
			encoded, marshalErr := json.Marshal(typed)
			if marshalErr == nil {
				rawPayload = string(encoded)
			}
		}
	}
	simulated, _ := fields["simulated"].(bool)

	return model.Vessel{
		MMSI:         mmsi,
		Name:         name,
		Latitude:     latitude,
		Longitude:    longitude,
		TimestampUTC: timestamp.UTC(),
		SOG:          sog,
		COG:          cog,
		Heading:      heading,
		Source:       source,
		Confidence:   confidence,
		LatencyMS:    latency,
		RawPayload:   rawPayload,
		Simulated:    simulated,
	}, nil
}

func stringField(fields map[string]any, key string) (string, error) {
	value, ok := fields[key]
	if !ok {
		return "", fmt.Errorf("%s is required", key)
	}
	text, ok := value.(string)
	if !ok || strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("%s must be a non-empty string", key)
	}
	return strings.TrimSpace(text), nil
}

func floatField(fields map[string]any, key string) (float64, error) {
	value, ok := fields[key]
	if !ok {
		return 0, fmt.Errorf("%s is required", key)
	}
	return number(value)
}

func optionalFloatField(fields map[string]any, key string, fallback float64) (float64, error) {
	value, ok := fields[key]
	if !ok || value == nil {
		return fallback, nil
	}
	return number(value)
}

func optionalIntField(fields map[string]any, key string, fallback int) (int, error) {
	value, ok := fields[key]
	if !ok || value == nil {
		return fallback, nil
	}
	numberValue, err := number(value)
	if err != nil {
		return 0, err
	}
	return int(numberValue), nil
}

func number(value any) (float64, error) {
	switch typed := value.(type) {
	case json.Number:
		return typed.Float64()
	case float64:
		return typed, nil
	case float32:
		return float64(typed), nil
	case int:
		return float64(typed), nil
	case string:
		return strconv.ParseFloat(strings.TrimSpace(typed), 64)
	default:
		return 0, fmt.Errorf("expected a number")
	}
}

func timeField(value any) (time.Time, error) {
	if value == nil {
		return time.Time{}, fmt.Errorf("timestamp is required")
	}
	switch typed := value.(type) {
	case string:
		parsed, err := time.Parse(time.RFC3339Nano, typed)
		if err == nil {
			return parsed, nil
		}
		unix, unixErr := strconv.ParseInt(typed, 10, 64)
		if unixErr != nil {
			return time.Time{}, err
		}
		return unixTime(unix), nil
	case json.Number:
		unix, err := typed.Int64()
		if err != nil {
			return time.Time{}, err
		}
		return unixTime(unix), nil
	case float64:
		return unixTime(int64(typed)), nil
	default:
		return time.Time{}, fmt.Errorf("invalid timestamp")
	}
}

func unixTime(value int64) time.Time {
	if value > 1000000000000 {
		return time.UnixMilli(value).UTC()
	}
	return time.Unix(value, 0).UTC()
}
