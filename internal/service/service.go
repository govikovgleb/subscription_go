package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/govikovgleb/subscription_go/internal/models"
	"github.com/govikovgleb/subscription_go/internal/repository"
)

var ErrInvalidInput = errors.New("invalid input")

type SubscriptionService interface {
	Create(ctx context.Context, input CreateSubscriptionInput) (*models.Subscription, error)
	GetByID(ctx context.Context, id string) (*models.Subscription, error)
	List(ctx context.Context, filters repository.ListFilters) ([]models.Subscription, int64, error)
	Update(ctx context.Context, id string, input UpdateSubscriptionInput) (*models.Subscription, error)
	Delete(ctx context.Context, id string) error
	GetSummary(ctx context.Context, filters repository.SummaryFilters) (*repository.SummaryResult, error)
}

type CreateSubscriptionInput struct {
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date"`
}

type UpdateSubscriptionInput struct {
	Price   *int    `json:"price"`
	EndDate *string `json:"end_date"`
}

type subscriptionService struct {
	repo repository.SubscriptionRepository
}

func NewSubscriptionService(repo repository.SubscriptionRepository) SubscriptionService {
	return &subscriptionService{repo: repo}
}

func (s *subscriptionService) Create(ctx context.Context, input CreateSubscriptionInput) (*models.Subscription, error) {
	startDate, endDate, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	sub := &models.Subscription{
		ServiceName: strings.TrimSpace(input.ServiceName),
		Price:       input.Price,
		UserID:      input.UserID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	if err := s.repo.Create(ctx, sub); err != nil {
		slog.Error("failed to create subscription", "error", err)
		return nil, err
	}

	slog.Info("subscription created", "id", sub.ID, "service", sub.ServiceName)
	return sub, nil
}

func (s *subscriptionService) GetByID(ctx context.Context, id string) (*models.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *subscriptionService) List(ctx context.Context, filters repository.ListFilters) ([]models.Subscription, int64, error) {
	if filters.Page < 1 {
		filters.Page = 1
	}
	if filters.PageSize < 1 || filters.PageSize > 100 {
		filters.PageSize = 20
	}
	return s.repo.List(ctx, filters)
}

func (s *subscriptionService) Update(ctx context.Context, id string, input UpdateSubscriptionInput) (*models.Subscription, error) {
	sub, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Price != nil {
		if *input.Price < 0 {
			return nil, ErrInvalidInput
		}
		sub.Price = *input.Price
	}
	if input.EndDate != nil {
		if *input.EndDate == "" {
			sub.EndDate = nil
		} else {
			endDate, err := models.ParseMMYYYY(*input.EndDate)
			if err != nil {
				return nil, ErrInvalidInput
			}
			sub.EndDate = &endDate
		}
	}

	if sub.EndDate != nil && sub.EndDate.Time.Before(sub.StartDate.Time) {
		return nil, ErrInvalidInput
	}

	if err := s.repo.Update(ctx, sub); err != nil {
		slog.Error("failed to update subscription", "error", err, "id", id)
		return nil, err
	}

	slog.Info("subscription updated", "id", id)
	return sub, nil
}

func (s *subscriptionService) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		slog.Error("failed to delete subscription", "error", err, "id", id)
		return err
	}

	slog.Info("subscription deleted", "id", id)
	return nil
}

func (s *subscriptionService) GetSummary(ctx context.Context, filters repository.SummaryFilters) (*repository.SummaryResult, error) {
	if filters.StartDate.IsZero() || filters.EndDate.IsZero() {
		return nil, ErrInvalidInput
	}
	if filters.EndDate.Before(filters.StartDate) {
		return nil, ErrInvalidInput
	}
	return s.repo.GetSummary(ctx, filters)
}

func validateCreateInput(input CreateSubscriptionInput) (models.CustomDate, *models.CustomDate, error) {
	if strings.TrimSpace(input.ServiceName) == "" {
		return models.CustomDate{}, nil, ErrInvalidInput
	}
	if input.Price < 0 {
		return models.CustomDate{}, nil, ErrInvalidInput
	}
	if input.UserID == "" {
		return models.CustomDate{}, nil, ErrInvalidInput
	}
	if input.StartDate == "" {
		return models.CustomDate{}, nil, ErrInvalidInput
	}

	startDate, err := models.ParseMMYYYY(input.StartDate)
	if err != nil {
		return models.CustomDate{}, nil, ErrInvalidInput
	}

	var endDate *models.CustomDate
	if input.EndDate != nil && *input.EndDate != "" {
		ed, err := models.ParseMMYYYY(*input.EndDate)
		if err != nil {
			return models.CustomDate{}, nil, ErrInvalidInput
		}
		if ed.Time.Before(startDate.Time) {
			return models.CustomDate{}, nil, ErrInvalidInput
		}
		endDate = &ed
	}

	return startDate, endDate, nil
}
