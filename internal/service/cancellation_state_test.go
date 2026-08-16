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

type failingUpdateRepository struct {
	service.Repository
	err error
}

func (r failingUpdateRepository) UpdateBooking(context.Context, domain.Booking) error {
	return r.err
}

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

func TestCancelReturnsPersistenceErrorWithoutChangingStoredBooking(t *testing.T) {
	base := store.NewMemoryRepository()
	saveErr := errors.New("booking update failed")
	bookings := service.NewBookingService(failingUpdateRepository{Repository: base, err: saveErr})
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
	if err := base.UpdateBooking(ctx, domain.Booking{
		ID: booking.ID, MemberID: booking.MemberID, PlotID: booking.PlotID,
		Date: booking.Date, Hours: booking.Hours, Status: domain.BookingCheckedIn,
	}); err != nil {
		t.Fatal(err)
	}

	canceled, err := bookings.Cancel(ctx, booking.ID)
	if !errors.Is(err, saveErr) {
		t.Fatalf("expected persistence error, got %v", err)
	}
	if canceled != (domain.Booking{}) {
		t.Fatalf("expected no canceled booking response, got %+v", canceled)
	}
	stored, found, err := base.FindBooking(ctx, booking.ID)
	if err != nil || !found {
		t.Fatalf("expected stored booking, found=%t err=%v", found, err)
	}
	if stored.Status != domain.BookingCheckedIn {
		t.Fatalf("expected storage to remain checked in, got %s", stored.Status)
	}
}
