package ingest

import (
	"fmt"
	"testing"
	"time"
)

func TestNormalizeValidPayload(t *testing.T) {
	now := time.Date(2026, 12, 26, 17, 0, 0, 0, time.UTC)
	payload := fmt.Sprintf(`{"mmsi":"710000001","name":"Teste","latitude":-23.5,"longitude":-46.6,"timestamp_utc":%q,"source":"COASTAL_SDR","confidence":0.96,"latency_ms":28,"sog":12.4}`, now.Format(time.RFC3339))
	vessel, err := Normalize([]byte(payload), now)
	if err != nil {
		t.Fatalf("Normalize returned error: %v", err)
	}
	if vessel.MMSI != "710000001" || vessel.Source != "COASTAL_SDR" || vessel.LatencyMS != 28 {
		t.Fatalf("unexpected vessel: %+v", vessel)
	}
	if !vessel.TimestampUTC.Equal(now) {
		t.Fatalf("timestamp mismatch: %s", vessel.TimestampUTC)
	}
}

func TestNormalizeRejectsInvalidPayloads(t *testing.T) {
	now := time.Date(2026, 12, 26, 17, 0, 0, 0, time.UTC)
	valid := func() string {
		return fmt.Sprintf(`{"mmsi":"710000001","latitude":-23.5,"longitude":-46.6,"timestamp_utc":%q,"source":"GLOBAL_SAIS"}`, now.Format(time.RFC3339))
	}
	tests := map[string]string{
		"missing mmsi":      `{"latitude":-23.5,"longitude":-46.6,"timestamp_utc":"2026-12-26T17:00:00Z","source":"GLOBAL_SAIS"}`,
		"invalid mmsi":      `{"mmsi":"123","latitude":-23.5,"longitude":-46.6,"timestamp_utc":"2026-12-26T17:00:00Z","source":"GLOBAL_SAIS"}`,
		"invalid latitude":  `{"mmsi":"710000001","latitude":91,"longitude":-46.6,"timestamp_utc":"2026-12-26T17:00:00Z","source":"GLOBAL_SAIS"}`,
		"invalid longitude": `{"mmsi":"710000001","latitude":-23.5,"longitude":181,"timestamp_utc":"2026-12-26T17:00:00Z","source":"GLOBAL_SAIS"}`,
		"old timestamp":     `{"mmsi":"710000001","latitude":-23.5,"longitude":-46.6,"timestamp_utc":"2026-12-26T16:00:00Z","source":"GLOBAL_SAIS"}`,
		"invalid source":    `{"mmsi":"710000001","latitude":-23.5,"longitude":-46.6,"timestamp_utc":"2026-12-26T17:00:00Z","source":"UNKNOWN"}`,
	}
	for name, payload := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Normalize([]byte(payload), now); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
	if _, err := Normalize([]byte(valid()), now.Add(time.Hour)); err == nil {
		t.Fatal("expected timestamp window error")
	}
}
