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

func TestReservationCountsEveryExistingBookingBeforeCheckingCapacity(t *testing.T) {
	repository := store.NewMemoryRepository()
	bookings := service.NewBookingService(repository)
	ctx := context.Background()
	day := time.Now().AddDate(0, 0, 2).Truncate(24 * time.Hour)
	for _, member := range []domain.Member{{ID: "m-1", Name: "Lin"}, {ID: "m-2", Name: "Maya"}, {ID: "m-3", Name: "Rui"}} {
		if err := bookings.AddMember(ctx, member); err != nil {
			t.Fatal(err)
		}
	}
	if err := bookings.AddPlot(ctx, domain.Plot{ID: "plot-1", Label: "Herb Terrace", MaxHours: 4}); err != nil {
		t.Fatal(err)
	}
	for _, memberID := range []string{"m-1", "m-2"} {
		if _, err := bookings.Reserve(ctx, memberID, "plot-1", day, 2); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := bookings.Reserve(ctx, "m-3", "plot-1", day, 1); !errors.Is(err, service.ErrPlotUnavailable) {
		t.Fatalf("expected full plot to reject another reservation, got %v", err)
	}
}
