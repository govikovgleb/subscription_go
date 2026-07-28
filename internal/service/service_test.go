package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/govikovgleb/subscription_go/internal/models"
	"github.com/govikovgleb/subscription_go/internal/repository"
)

type mockRepo struct {
	subs map[string]*models.Subscription
}

func newMockRepo() *mockRepo {
	return &mockRepo{subs: make(map[string]*models.Subscription)}
}

func (m *mockRepo) Create(ctx context.Context, sub *models.Subscription) error {
	if sub.ID == "" {
		sub.ID = uuid.New().String()
	}
	m.subs[sub.ID] = sub
	return nil
}

func (m *mockRepo) GetByID(ctx context.Context, id string) (*models.Subscription, error) {
	sub, ok := m.subs[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return sub, nil
}

func (m *mockRepo) List(ctx context.Context, filters repository.ListFilters) ([]models.Subscription, int64, error) {
	var result []models.Subscription
	for _, sub := range m.subs {
		result = append(result, *sub)
	}
	return result, int64(len(result)), nil
}

func (m *mockRepo) Update(ctx context.Context, sub *models.Subscription) error {
	m.subs[sub.ID] = sub
	return nil
}

func (m *mockRepo) Delete(ctx context.Context, id string) error {
	if _, ok := m.subs[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.subs, id)
	return nil
}

func (m *mockRepo) GetSummary(ctx context.Context, filters repository.SummaryFilters) (*repository.SummaryResult, error) {
	total := 0
	for _, sub := range m.subs {
		endDate := sub.EndDate
		if endDate == nil || endDate.Time.IsZero() || endDate.Time.After(filters.EndDate) {
			endDate = &models.CustomDate{Time: filters.EndDate}
		}
		if sub.StartDate.Time.After(endDate.Time) || sub.StartDate.Time.After(filters.EndDate) || endDate.Time.Before(filters.StartDate) {
			continue
		}
		if filters.UserID != "" && sub.UserID != filters.UserID {
			continue
		}
		if filters.ServiceName != "" && sub.ServiceName != filters.ServiceName {
			continue
		}
		overlapStart := sub.StartDate.Time
		if filters.StartDate.After(overlapStart) {
			overlapStart = filters.StartDate
		}
		overlapEnd := endDate.Time
		if filters.EndDate.Before(overlapEnd) {
			overlapEnd = filters.EndDate
		}
		months := (overlapEnd.Year()-overlapStart.Year())*12 + int(overlapEnd.Month()) - int(overlapStart.Month()) + 1
		if months < 1 {
			continue
		}
		total += sub.Price * months
	}
	return &repository.SummaryResult{TotalCost: total}, nil
}

func TestCreate(t *testing.T) {
	repo := newMockRepo()
	svc := NewSubscriptionService(repo)

	input := CreateSubscriptionInput{
		ServiceName: "Яндекс Плюс",
		Price:       400,
		UserID:      "550e8400-e29b-41d4-a716-446655440000",
		StartDate:   "01-2024",
	}

	sub, err := svc.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sub.ServiceName != "Яндекс Плюс" {
		t.Errorf("expected service_name 'Яндекс Плюс', got %q", sub.ServiceName)
	}
	if sub.Price != 400 {
		t.Errorf("expected price 400, got %d", sub.Price)
	}
}

func TestCreateInvalidInput(t *testing.T) {
	repo := newMockRepo()
	svc := NewSubscriptionService(repo)

	tests := []struct {
		name  string
		input CreateSubscriptionInput
	}{
		{
			name:  "empty service_name",
			input: CreateSubscriptionInput{Price: 400, UserID: "550e8400-e29b-41d4-a716-446655440000", StartDate: "01-2024"},
		},
		{
			name:  "negative price",
			input: CreateSubscriptionInput{ServiceName: "Test", Price: -1, UserID: "550e8400-e29b-41d4-a716-446655440000", StartDate: "01-2024"},
		},
		{
			name:  "empty user_id",
			input: CreateSubscriptionInput{ServiceName: "Test", Price: 400, StartDate: "01-2024"},
		},
		{
			name:  "invalid date format",
			input: CreateSubscriptionInput{ServiceName: "Test", Price: 400, UserID: "550e8400-e29b-41d4-a716-446655440000", StartDate: "2024-01"},
		},
		{
			name:  "whitespace service_name",
			input: CreateSubscriptionInput{ServiceName: "   ", Price: 400, UserID: "550e8400-e29b-41d4-a716-446655440000", StartDate: "01-2024"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), tt.input)
			if err != ErrInvalidInput {
				t.Errorf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestGetByID(t *testing.T) {
	repo := newMockRepo()
	svc := NewSubscriptionService(repo)

	input := CreateSubscriptionInput{
		ServiceName: "Кинопоиск",
		Price:       200,
		UserID:      "550e8400-e29b-41d4-a716-446655440000",
		StartDate:   "03-2024",
	}
	sub, _ := svc.Create(context.Background(), input)

	found, err := svc.GetByID(context.Background(), sub.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found.ServiceName != "Кинопоиск" {
		t.Errorf("expected 'Кинопоиск', got %q", found.ServiceName)
	}
}

func TestGetByIDNotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewSubscriptionService(repo)

	_, err := svc.GetByID(context.Background(), "nonexistent")
	if err != repository.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestGetSummary(t *testing.T) {
	repo := newMockRepo()
	svc := NewSubscriptionService(repo)

	svc.Create(context.Background(), CreateSubscriptionInput{
		ServiceName: "Яндекс Плюс", Price: 400, UserID: "user-1", StartDate: "01-2024",
	})
	svc.Create(context.Background(), CreateSubscriptionInput{
		ServiceName: "Кинопоиск", Price: 200, UserID: "user-1", StartDate: "03-2024",
	})
	svc.Create(context.Background(), CreateSubscriptionInput{
		ServiceName: "VK Музыка", Price: 150, UserID: "user-2", StartDate: "06-2024",
	})

	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	summary, err := svc.GetSummary(context.Background(), repository.SummaryFilters{
		StartDate: start,
		EndDate:   end,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 400 * 12 (Яндекс Плюс) + 200 * 10 (Кинопоиск) + 150 * 7 (VK Музыка) = 7850
	if summary.TotalCost != 7850 {
		t.Errorf("expected total 7850, got %d", summary.TotalCost)
	}
}

func TestUpdatePrice(t *testing.T) {
	repo := newMockRepo()
	svc := NewSubscriptionService(repo)

	created, _ := svc.Create(context.Background(), CreateSubscriptionInput{
		ServiceName: "Яндекс Плюс", Price: 400, UserID: "user-1", StartDate: "01-2024",
	})

	newPrice := 500
	updated, err := svc.Update(context.Background(), created.ID, UpdateSubscriptionInput{Price: &newPrice})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Price != 500 {
		t.Errorf("expected price 500, got %d", updated.Price)
	}
}

func TestUpdateEndDate(t *testing.T) {
	repo := newMockRepo()
	svc := NewSubscriptionService(repo)

	created, _ := svc.Create(context.Background(), CreateSubscriptionInput{
		ServiceName: "Яндекс Плюс", Price: 400, UserID: "user-1", StartDate: "01-2024",
	})

	endDate := "12-2024"
	updated, err := svc.Update(context.Background(), created.ID, UpdateSubscriptionInput{EndDate: &endDate})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.EndDate == nil {
		t.Fatal("expected end_date to be set")
	}
}

func TestUpdateEndDateBeforeStartDate(t *testing.T) {
	repo := newMockRepo()
	svc := NewSubscriptionService(repo)

	created, _ := svc.Create(context.Background(), CreateSubscriptionInput{
		ServiceName: "Яндекс Плюс", Price: 400, UserID: "user-1", StartDate: "06-2024",
	})

	endDate := "01-2024"
	_, err := svc.Update(context.Background(), created.ID, UpdateSubscriptionInput{EndDate: &endDate})
	if err != ErrInvalidInput {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestUpdateNotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewSubscriptionService(repo)

	price := 500
	_, err := svc.Update(context.Background(), "nonexistent", UpdateSubscriptionInput{Price: &price})
	if err != repository.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestUpdateNegativePrice(t *testing.T) {
	repo := newMockRepo()
	svc := NewSubscriptionService(repo)

	created, _ := svc.Create(context.Background(), CreateSubscriptionInput{
		ServiceName: "Яндекс Плюс", Price: 400, UserID: "user-1", StartDate: "01-2024",
	})

	price := -1
	_, err := svc.Update(context.Background(), created.ID, UpdateSubscriptionInput{Price: &price})
	if err != ErrInvalidInput {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}
