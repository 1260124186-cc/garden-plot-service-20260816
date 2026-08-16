package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/1260124186-cc/garden-plot-service-20260816/internal/domain"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/service"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/store"
)

func TestReservationLifecycleAndCapacity(t *testing.T) {
	repository := store.NewMemoryRepository()
	bookings := service.NewBookingService(repository)
	ctx := context.Background()
	day := time.Now().AddDate(0, 0, 2).Truncate(24 * time.Hour)

	for _, member := range []domain.Member{{ID: "m-1", Name: "Lin"}, {ID: "m-2", Name: "Maya"}} {
		if err := bookings.AddMember(ctx, member); err != nil {
			t.Fatal(err)
		}
	}
	if err := bookings.AddPlot(ctx, domain.Plot{ID: "plot-1", Label: "Herb Terrace", MaxHours: 4}); err != nil {
		t.Fatal(err)
	}
	first, err := bookings.Reserve(ctx, "m-1", "plot-1", day, 3)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bookings.Reserve(ctx, "m-2", "plot-1", day, 2); !errors.Is(err, service.ErrPlotUnavailable) {
		t.Fatalf("expected capacity error, got %v", err)
	}
	if _, err := bookings.CheckIn(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := bookings.Cancel(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	second, err := bookings.Reserve(ctx, "m-2", "plot-1", day, 4)
	if err != nil {
		t.Fatalf("canceled booking should release capacity: %v", err)
	}
	if second.Status != domain.BookingScheduled {
		t.Fatalf("unexpected booking status: %s", second.Status)
	}
}
