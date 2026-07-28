package repository

import (
	"context"
	"errors"
	"time"

	"github.com/govikovgleb/subscription_go/internal/models"
	"gorm.io/gorm"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, sub *models.Subscription) error
	GetByID(ctx context.Context, id string) (*models.Subscription, error)
	List(ctx context.Context, filters ListFilters) ([]models.Subscription, int64, error)
	Update(ctx context.Context, sub *models.Subscription) error
	Delete(ctx context.Context, id string) error
	GetSummary(ctx context.Context, filters SummaryFilters) (*SummaryResult, error)
}

type ListFilters struct {
	UserID      string
	ServiceName string
	Page        int
	PageSize    int
}

type SummaryFilters struct {
	UserID      string
	ServiceName string
	StartDate   time.Time
	EndDate     time.Time
}

type SummaryResult struct {
	TotalCost int `json:"total_cost"`
}

type subscriptionRepo struct {
	db *gorm.DB
}

func NewSubscriptionRepository(db *gorm.DB) SubscriptionRepository {
	return &subscriptionRepo{db: db}
}

func (r *subscriptionRepo) Create(ctx context.Context, sub *models.Subscription) error {
	return r.db.WithContext(ctx).Create(sub).Error
}

func (r *subscriptionRepo) GetByID(ctx context.Context, id string) (*models.Subscription, error) {
	var sub models.Subscription
	err := r.db.WithContext(ctx).First(&sub, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &sub, nil
}

func (r *subscriptionRepo) List(ctx context.Context, filters ListFilters) ([]models.Subscription, int64, error) {
	var subs []models.Subscription
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Subscription{})

	if filters.UserID != "" {
		query = query.Where("user_id = ?", filters.UserID)
	}
	if filters.ServiceName != "" {
		query = query.Where("service_name = ?", filters.ServiceName)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (filters.Page - 1) * filters.PageSize
	err := query.Offset(offset).Limit(filters.PageSize).Order("start_date DESC").Find(&subs).Error
	return subs, total, err
}

func (r *subscriptionRepo) Update(ctx context.Context, sub *models.Subscription) error {
	return r.db.WithContext(ctx).Save(sub).Error
}

func (r *subscriptionRepo) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&models.Subscription{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *subscriptionRepo) GetSummary(ctx context.Context, filters SummaryFilters) (*SummaryResult, error) {
	var result struct {
		TotalCost int
	}

	query := r.db.WithContext(ctx).Model(&models.Subscription{})

	query = query.Where(
		"start_date <= ? AND (end_date IS NULL OR end_date >= ?)",
		filters.EndDate,
		filters.StartDate,
	)

	if filters.UserID != "" {
		query = query.Where("user_id = ?", filters.UserID)
	}
	if filters.ServiceName != "" {
		query = query.Where("service_name = ?", filters.ServiceName)
	}

	// count price * months of overlap with the requested period
	query = query.Select(`
		COALESCE(SUM(
			price * (
				EXTRACT(YEAR FROM LEAST(COALESCE(end_date, ?), ?)) * 12 +
				EXTRACT(MONTH FROM LEAST(COALESCE(end_date, ?), ?)) -
				EXTRACT(YEAR FROM GREATEST(start_date, ?)) * 12 -
				EXTRACT(MONTH FROM GREATEST(start_date, ?)) + 1
			)
		), 0) as total_cost`,
		filters.EndDate, filters.EndDate,
		filters.EndDate, filters.EndDate,
		filters.StartDate,
		filters.StartDate,
	)

	err := query.Scan(&result).Error
	if err != nil {
		return nil, err
	}

	return &SummaryResult{
		TotalCost: result.TotalCost,
	}, nil
}

// ErrNotFound is defined here to keep repository errors self-contained.
var ErrNotFound = errors.New("subscription not found")
