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

var errWriteFailed = errors.New("simulated storage write failed")

type updateFailRepository struct {
	*store.MemoryRepository
}

func (r updateFailRepository) UpdateBooking(context.Context, domain.Booking) error {
	return errWriteFailed
}

func prepareCheckedInBooking(t *testing.T) (*service.BookingService, string) {
	t.Helper()
	repository := updateFailRepository{MemoryRepository: store.NewMemoryRepository()}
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
	return bookings, booking.ID
}

func TestCheckInReturnsStorageUpdateFailure(t *testing.T) {
	bookings, bookingID := prepareCheckedInBooking(t)
	_, err := bookings.CheckIn(context.Background(), bookingID)
	if !errors.Is(err, errWriteFailed) {
		t.Fatalf("expected storage error, got %v", err)
	}
}
