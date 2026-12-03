package database

import (
	"context"

	"gorm.io/gorm"
)

type Provider func(ctx context.Context) (*gorm.DB, error)
