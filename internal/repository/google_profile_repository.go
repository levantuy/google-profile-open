package repository

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"google-profile-open/internal/dto"
	"google-profile-open/internal/model"
)

type GoogleProfileRepository interface {
	FindForOpen(ctx context.Context, criteria dto.GoogleProfileCriteria, pageable dto.Pageable) ([]model.GoogleProfile, int64, error)
	Health(ctx context.Context) error
}

type googleProfileRepository struct {
	db *gorm.DB
}

func NewGoogleProfileRepository(db *gorm.DB) GoogleProfileRepository {
	return &googleProfileRepository{db: db}
}

func (r *googleProfileRepository) FindForOpen(ctx context.Context, criteria dto.GoogleProfileCriteria, pageable dto.Pageable) ([]model.GoogleProfile, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.GoogleProfile{}).Joins("LEFT JOIN email ON email.id = google_profile.email_id")

	query = applyCriteria(query, criteria)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count profiles: %w", err)
	}

	for _, sort := range pageable.Sort {
		column := mapSortField(sort.Field)
		direction := "ASC"
		if !sort.Asc {
			direction = "DESC"
		}
		query = query.Order(column + " " + direction)
	}

	var rows []model.GoogleProfile
	offset := pageable.Page * pageable.Size
	if err := query.Preload("Email").Offset(offset).Limit(pageable.Size).Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("find profiles: %w", err)
	}

	return rows, total, nil
}

func (r *googleProfileRepository) Health(ctx context.Context) error {
	sqlDB, err := r.db.WithContext(ctx).DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

func applyCriteria(query *gorm.DB, criteria dto.GoogleProfileCriteria) *gorm.DB {
	if criteria.ID != nil {
		query = query.Where("google_profile.id = ?", *criteria.ID)
	}
	if criteria.IDGTE != nil {
		query = query.Where("google_profile.id >= ?", *criteria.IDGTE)
	}
	if criteria.IDLTE != nil {
		query = query.Where("google_profile.id <= ?", *criteria.IDLTE)
	}
	if criteria.ComputerID != nil {
		query = query.Where("google_profile.computer_id = ?", *criteria.ComputerID)
	}
	if criteria.ProfileID != nil {
		query = query.Where("LOWER(google_profile.profile_id) LIKE LOWER(?)", "%"+strings.TrimSpace(*criteria.ProfileID)+"%")
	}
	if criteria.ProfileIDSpecified != nil {
		if *criteria.ProfileIDSpecified {
			query = query.Where("google_profile.profile_id IS NOT NULL AND TRIM(google_profile.profile_id) <> ''")
		} else {
			query = query.Where("google_profile.profile_id IS NULL OR TRIM(google_profile.profile_id) = ''")
		}
	}
	if criteria.Status != nil {
		query = query.Where("google_profile.status = ?", *criteria.Status)
	}
	if criteria.Email != nil {
		value := strings.TrimSpace(*criteria.Email)
		if value != "" {
			query = query.Where("LOWER(email.email) = LOWER(?)", value)
		}
	}
	if criteria.From != nil {
		query = query.Where("google_profile.create_at >= ?", *criteria.From)
	}
	if criteria.To != nil {
		query = query.Where("google_profile.create_at <= ?", *criteria.To)
	}
	return query
}

func mapSortField(field string) string {
	switch strings.ToLower(strings.TrimSpace(field)) {
	case "id":
		return "google_profile.id"
	case "profileid", "profile_id":
		return "google_profile.profile_id"
	case "status":
		return "google_profile.status"
	case "createat", "create_at":
		return "google_profile.create_at"
	case "email":
		return "email.email"
	default:
		return "google_profile.id"
	}
}
