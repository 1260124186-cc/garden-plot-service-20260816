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

func TestReservationForMissingPlotReturnsNotFoundInsteadOfPanicking(t *testing.T) {
	repository := store.NewMemoryRepository()
	bookings := service.NewBookingService(repository)
	ctx := context.Background()
	if err := bookings.AddMember(ctx, domain.Member{ID: "m-1", Name: "Lin"}); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("missing plot must not panic: %v", recovered)
		}
	}()
	_, err := bookings.Reserve(ctx, "m-1", "missing", time.Now().AddDate(0, 0, 2), 1)
	if !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("expected not found error, got %v", err)
	}
}
