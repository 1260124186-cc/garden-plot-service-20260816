package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/1260124186-cc/garden-plot-service-20260816/internal/domain"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/store"
)

func TestCanceledBookingQueryStopsBeforeReadingData(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := store.NewMemoryRepository().ListBookings(ctx, time.Now(), time.Now())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context error, got %v", err)
	}
}

func TestCanceledBookingQueryStopsDuringFiltering(t *testing.T) {
	repository := store.NewMemoryRepository()
	day := time.Date(2026, time.August, 20, 0, 0, 0, 0, time.UTC)
	for _, booking := range []domain.Booking{
		{ID: "booking-1", Date: day},
		{ID: "booking-2", Date: day},
	} {
		if err := repository.SaveBooking(context.Background(), booking); err != nil {
			t.Fatal(err)
		}
	}

	base, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx := &cancelAfterChecksContext{Context: base, cancel: cancel, remaining: 2}
	_, err := repository.ListBookings(ctx, day, day)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected filtering to stop after cancellation, got %v", err)
	}
}

func TestListBookingsFiltersNormalDateRange(t *testing.T) {
	repository := store.NewMemoryRepository()
	from := time.Date(2026, time.August, 20, 0, 0, 0, 0, time.UTC)
	for _, booking := range []domain.Booking{
		{ID: "before", Date: from.AddDate(0, 0, -1)},
		{ID: "inside", Date: from},
		{ID: "after", Date: from.AddDate(0, 0, 1)},
	} {
		if err := repository.SaveBooking(context.Background(), booking); err != nil {
			t.Fatal(err)
		}
	}

	bookings, err := repository.ListBookings(context.Background(), from, from)
	if err != nil {
		t.Fatal(err)
	}
	if len(bookings) != 1 || bookings[0].ID != "inside" {
		t.Fatalf("expected only the in-range booking, got %#v", bookings)
	}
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
