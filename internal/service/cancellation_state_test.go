package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/1260124186-cc/garden-plot-service-20260816/internal/domain"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/service"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/store"
)

func TestCancelReturnsThePersistedCanceledState(t *testing.T) {
	repository := store.NewMemoryRepository()
	bookings := service.NewBookingService(repository)
	ctx := context.Background()
	day := time.Now().AddDate(0, 0, 2).Truncate(24 * time.Hour)
	if err := bookings.AddMember(ctx, domain.Member{ID: "m-1", Name: "Lin"}); err != nil {
		t.Fatal(err)
	}
	if err := bookings.AddPlot(ctx, domain.Plot{ID: "plot-1", Label: "Herb Terrace", MaxHours: 4}); err != nil {
		t.Fatal(err)
	}
	booking, err := bookings.Reserve(ctx, "m-1", "plot-1", day, 2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bookings.CheckIn(ctx, booking.ID); err != nil {
		t.Fatal(err)
	}
	canceled, err := bookings.Cancel(ctx, booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	if canceled.Status != domain.BookingCanceled {
		t.Fatalf("expected canceled response state, got %s", canceled.Status)
	}
}
