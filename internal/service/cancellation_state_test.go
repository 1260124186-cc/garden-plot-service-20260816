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

// failingRepository 在 UpdateBooking 达到失败次数时返回错误，用于验证保存失败不能伪装成已取消。
type failingRepository struct {
	service.Repository
	updateErr error
	failAfter int
	calls     int
}

func (r *failingRepository) UpdateBooking(ctx context.Context, booking domain.Booking) error {
	r.calls++
	if r.calls > r.failAfter {
		return r.updateErr
	}
	return r.Repository.UpdateBooking(ctx, booking)
}

func TestCancelSurfacesPersistFailure(t *testing.T) {
	repository := &failingRepository{Repository: store.NewMemoryRepository(), updateErr: errors.New("persist failed"), failAfter: 1}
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
	if !errors.Is(err, repository.updateErr) {
		t.Fatalf("expected persist error to surface, got %v", err)
	}
	if canceled.Status == domain.BookingCanceled {
		t.Fatalf("保存失败时不应伪装成已取消，got %s", canceled.Status)
	}
}
