package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/1260124186-cc/garden-plot-service-20260816/internal/domain"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/service"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/store"
)

func TestUsageReportIncludesEveryBookingInTheDateRange(t *testing.T) {
	repository := store.NewMemoryRepository()
	bookings := service.NewBookingService(repository)
	reports := service.NewReportService(repository)
	ctx := context.Background()
	day := time.Now().AddDate(0, 0, 2).Truncate(24 * time.Hour)
	for _, member := range []domain.Member{{ID: "m-1", Name: "Lin"}, {ID: "m-2", Name: "Maya"}} {
		if err := bookings.AddMember(ctx, member); err != nil {
			t.Fatal(err)
		}
	}
	if err := bookings.AddPlot(ctx, domain.Plot{ID: "plot-1", Label: "Herb Terrace", MaxHours: 8}); err != nil {
		t.Fatal(err)
	}
	for _, memberID := range []string{"m-1", "m-2"} {
		if _, err := bookings.Reserve(ctx, memberID, "plot-1", day, 2); err != nil {
			t.Fatal(err)
		}
	}
	report, err := reports.Usage(ctx, day, day)
	if err != nil {
		t.Fatal(err)
	}
	if report.Scheduled != 2 || report.ReservedHours != 4 {
		t.Fatalf("expected both bookings in the report, got %+v", report)
	}
}

func TestUsageReportIncludesBookingsAtDifferentTimesOnTheSameDay(t *testing.T) {
	repository := store.NewMemoryRepository()
	bookings := service.NewBookingService(repository)
	reports := service.NewReportService(repository)
	ctx := context.Background()
	day := time.Now().AddDate(0, 0, 2).Truncate(24 * time.Hour)
	for _, member := range []domain.Member{{ID: "m-1", Name: "Lin"}, {ID: "m-2", Name: "Maya"}} {
		if err := bookings.AddMember(ctx, member); err != nil {
			t.Fatal(err)
		}
	}
	if err := bookings.AddPlot(ctx, domain.Plot{ID: "plot-1", Label: "Herb Terrace", MaxHours: 8}); err != nil {
		t.Fatal(err)
	}
	for _, reservation := range []struct {
		memberID string
		date     time.Time
	}{
		{memberID: "m-1", date: day.Add(9 * time.Hour)},
		{memberID: "m-2", date: day.Add(15 * time.Hour)},
	} {
		if _, err := bookings.Reserve(ctx, reservation.memberID, "plot-1", reservation.date, 2); err != nil {
			t.Fatal(err)
		}
	}

	report, err := reports.Usage(ctx, day, day)
	if err != nil {
		t.Fatal(err)
	}
	if report.Scheduled != 2 || report.ReservedHours != 4 {
		t.Fatalf("expected all same-day bookings in the report, got %+v", report)
	}
}
