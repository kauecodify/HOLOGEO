package store

import (
	"context"
	"testing"
	"time"

	"hologeo/internal/model"
)

func TestMemoryMergeKeepsOneActiveVesselAndHistory(t *testing.T) {
	repository := NewMemory()
	now := time.Date(2026, 12, 26, 17, 0, 0, 0, time.UTC)
	global := model.Vessel{MMSI: "710000001", Latitude: -23, Longitude: -46, TimestampUTC: now, Source: model.SourceGlobalSAIS, Confidence: .82, LatencyMS: 200}
	coastal := global
	coastal.Source = model.SourceCoastalSDR
	coastal.Confidence = .96
	coastal.LatencyMS = 25
	if err := repository.Ingest(context.Background(), global); err != nil {
		t.Fatal(err)
	}
	if err := repository.Ingest(context.Background(), coastal); err != nil {
		t.Fatal(err)
	}
	active, err := repository.Active(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 1 || active[0].Source != model.SourceCoastalSDR {
		t.Fatalf("unexpected active vessels: %+v", active)
	}
	history, err := repository.History(context.Background(), global.MMSI)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 {
		t.Fatalf("expected continuous history, got %d readings", len(history))
	}
}

func TestMemoryMergeUsesConfidenceAndLocalSourceAsTieBreakers(t *testing.T) {
	repository := NewMemory()
	now := time.Now().UTC()
	first := model.Vessel{MMSI: "710000002", TimestampUTC: now, Source: model.SourceGlobalSAIS, Confidence: .8, LatencyMS: 10}
	second := first
	second.Source = model.SourceBRSGDC
	second.Confidence = .8
	if err := repository.Ingest(context.Background(), first); err != nil {
		t.Fatal(err)
	}
	if err := repository.Ingest(context.Background(), second); err != nil {
		t.Fatal(err)
	}
	active, _ := repository.Active(context.Background())
	if len(active) != 1 || active[0].Source != model.SourceBRSGDC {
		t.Fatalf("local source should win tie: %+v", active)
	}
}
