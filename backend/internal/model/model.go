package model

import "time"

type Source string

const (
	SourceBRSGDC     Source = "BR_SGDC"
	SourceINPE       Source = "INPE_CBERS"
	SourceGlobalSAIS Source = "GLOBAL_SAIS"
	SourceCoastalSDR Source = "COASTAL_SDR"
)

func (s Source) Local() bool {
	return s == SourceBRSGDC || s == SourceINPE || s == SourceCoastalSDR
}

type Vessel struct {
	MMSI         string    `json:"mmsi"`
	Name         string    `json:"name"`
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	TimestampUTC time.Time `json:"timestamp_utc"`
	SOG          float64   `json:"sog"`
	COG          float64   `json:"cog"`
	Heading      float64   `json:"heading"`
	Source       Source    `json:"source"`
	Confidence   float64   `json:"confidence"`
	LatencyMS    int       `json:"latency_ms"`
	RawPayload   string    `json:"raw_payload"`
	Simulated    bool      `json:"simulated"`
}

type GeoPosition struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Altitude  float64 `json:"altitude_km"`
}

type Footprint struct {
	Center   GeoPosition `json:"center"`
	RadiusKM float64     `json:"radius_km"`
}

type Pass struct {
	AOS          time.Time `json:"aos_utc"`
	LOS          time.Time `json:"los_utc"`
	MaxElevation float64   `json:"max_elevation_deg"`
}

type Satellite struct {
	Name      string      `json:"name"`
	NoradID   int         `json:"norad_id"`
	Source    Source      `json:"source"`
	Simulated bool        `json:"simulated"`
	Position  GeoPosition `json:"position"`
	Footprint Footprint   `json:"footprint"`
	NextPass  *Pass       `json:"next_pass,omitempty"`
}

type Interlock struct {
	DomeClosed    bool `json:"dome_closed"`
	RotationOK    bool `json:"rotation_ok"`
	EmergencyStop bool `json:"emergency_stop"`
	Homing        bool `json:"homing"`
	LaserEnabled  bool `json:"laser_enabled"`
}

type McuFrame struct {
	Sequence        uint64  `json:"sequence"`
	TimestampUnixMS int64   `json:"timestamp_unix_ms"`
	RateHz          int     `json:"rate_hz"`
	AzimuthDeg      float64 `json:"azimuth_deg"`
	ElevationDeg    float64 `json:"elevation_deg"`
	PrismDeg        float64 `json:"prism_deg"`
	Homing          bool    `json:"homing"`
	Interlock       bool    `json:"interlock"`
	LaserEnabled    bool    `json:"laser_enabled"`
	CRC32           uint32  `json:"crc32"`
}

type Snapshot struct {
	Sequence    uint64      `json:"sequence"`
	GeneratedAt time.Time   `json:"generated_at_utc"`
	RateHz      int         `json:"rate_hz"`
	LinkStatus  string      `json:"link_status"`
	Vessels     []Vessel    `json:"vessels"`
	Satellites  []Satellite `json:"satellites"`
	Interlock   Interlock   `json:"interlock"`
	Mcu         McuFrame    `json:"mcu"`
	Simulated   bool        `json:"simulated"`
}
