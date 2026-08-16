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

func TestCanceledUsageQueryStopsBeforeGeneratingAReport(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := service.NewReportService(store.NewMemoryRepository()).Usage(ctx, time.Now(), time.Now())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled request to stop the report, got %v", err)
	}
}

func TestCanceledUsageQueryStopsDuringReportAggregation(t *testing.T) {
	base, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx := &cancelAfterChecksContext{Context: base, cancel: cancel, remaining: 2}
	bookings := []domain.Booking{
		{ID: "booking-1", Status: domain.BookingScheduled, Hours: 1},
		{ID: "booking-2", Status: domain.BookingCheckedIn, Hours: 2},
	}

	_, err := service.NewReportService(bookingsRepository{bookings: bookings}).Usage(ctx, time.Now(), time.Now())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected report aggregation to stop after cancellation, got %v", err)
	}
}

type bookingsRepository struct {
	service.Repository
	bookings []domain.Booking
}

func (r bookingsRepository) ListBookings(context.Context, time.Time, time.Time) ([]domain.Booking, error) {
	return r.bookings, nil
}

type cancelAfterChecksContext struct {
	context.Context
	cancel    context.CancelFunc
	remaining int
}

func (c *cancelAfterChecksContext) Err() error {
	if c.remaining == 0 {
		c.cancel()
	} else {
		c.remaining--
	}
	return c.Context.Err()
}
