package store

import (
	"context"

	"hologeo/internal/model"
)

type Store interface {
	Ingest(context.Context, model.Vessel) error
	Active(context.Context) ([]model.Vessel, error)
	History(context.Context, string) ([]model.Vessel, error)
	Close() error
}
