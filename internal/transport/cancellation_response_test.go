package transport_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/1260124186-cc/garden-plot-service-20260816/internal/domain"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/service"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/store"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/transport"
)

type failingUpdateRepository struct {
	service.Repository
	err error
}

func (r failingUpdateRepository) UpdateBooking(context.Context, domain.Booking) error {
	return r.err
}

func TestCancelEndpointReturnsCompletedCancellation(t *testing.T) {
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
	handler := transport.NewHandler(bookings, service.NewReportService(repository))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodDelete, "/bookings/"+booking.ID, nil))
	if response.Code != http.StatusOK || !bytes.Contains(response.Body.Bytes(), []byte(`"status":"canceled"`)) {
		t.Fatalf("expected completed cancellation response, got %d: %s", response.Code, response.Body.String())
	}
}

func TestCancelEndpointReturnsPersistenceFailure(t *testing.T) {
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

	handler := transport.NewHandler(bookings, service.NewReportService(base))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodDelete, "/bookings/"+booking.ID, nil))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected persistence failure response, got %d: %s", response.Code, response.Body.String())
	}
	if bytes.Contains(response.Body.Bytes(), []byte(`"status":"canceled"`)) {
		t.Fatalf("cancellation must not be reported as successful: %s", response.Body.String())
	}
}
