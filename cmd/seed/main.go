package main

import (
	"log/slog"
	"os"

	"github.com/govikovgleb/subscription_go/internal/config"
	"github.com/govikovgleb/subscription_go/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.Load()

	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}

	subs := []models.Subscription{
		{ServiceName: "Яндекс Плюс", Price: 400, UserID: "550e8400-e29b-41d4-a716-446655440000", StartDate: mustParse("01-2024")},
		{ServiceName: "Кинопоиск", Price: 200, UserID: "550e8400-e29b-41d4-a716-446655440000", StartDate: mustParse("03-2024")},
		{ServiceName: "VK Музыка", Price: 150, UserID: "660e8400-e29b-41d4-a716-446655440001", StartDate: mustParse("06-2024")},
		{ServiceName: "Иви", Price: 400, UserID: "660e8400-e29b-41d4-a716-446655440001", StartDate: mustParse("01-2025")},
		{ServiceName: "Okko", Price: 300, UserID: "550e8400-e29b-41d4-a716-446655440000", StartDate: mustParse("12-2024"), EndDate: ptrDate(mustParse("06-2025"))},
	}

	for _, sub := range subs {
		if err := db.Create(&sub).Error; err != nil {
			slog.Error("failed to create subscription", "error", err, "service", sub.ServiceName)
		} else {
			slog.Info("created subscription", "service", sub.ServiceName, "price", sub.Price)
		}
	}

	slog.Info("seeding completed")
}

func mustParse(s string) models.CustomDate {
	d, err := models.ParseMMYYYY(s)
	if err != nil {
		panic(err)
	}
	return d
}

func ptrDate(d models.CustomDate) *models.CustomDate {
	return &d
}
