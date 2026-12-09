// Package plan stores the internet plan's promised speeds, set from the settings page
package plan

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// Plan is the promised speed in Mbit/s; zero means not set
type Plan struct {
	// ID is always 1: there is one plan
	ID       uint    `json:"-"        gorm:"primaryKey"`
	Download float64 `json:"download"`
	Upload   float64 `json:"upload"`
}

func Register(db *gorm.DB) error {
	return db.AutoMigrate(&Plan{})
}

type Repository struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Get returns the plan, or a zero plan when none has been saved
func (r *Repository) Get(ctx context.Context) (Plan, error) {
	p, err := gorm.G[Plan](r.db).Where("id = ?", 1).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Plan{}, nil
	}
	if err != nil {
		return Plan{}, fmt.Errorf("get plan: %w", err)
	}
	return p, nil
}

func (r *Repository) Set(ctx context.Context, p Plan) error {
	p.ID = 1
	if err := r.db.WithContext(ctx).Save(&p).Error; err != nil {
		return fmt.Errorf("save plan: %w", err)
	}
	return nil
}
