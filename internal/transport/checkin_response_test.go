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
	*store.MemoryRepository
}

func (r failingUpdateRepository) UpdateBooking(context.Context, domain.Booking) error {
	return errors.New("simulated storage write failed")
}

func TestCheckInReportsStorageFailureAsServerError(t *testing.T) {
	repository := failingUpdateRepository{MemoryRepository: store.NewMemoryRepository()}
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
	handler := transport.NewHandler(bookings, service.NewReportService(repository))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/bookings/"+booking.ID+"/check-in", nil))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 when check-in cannot be saved, got %d: %s", response.Code, response.Body.String())
	}
}

func TestValidationErrorsRemainBadRequest(t *testing.T) {
	repository := store.NewMemoryRepository()
	handler := transport.NewHandler(service.NewBookingService(repository), service.NewReportService(repository))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/members", bytes.NewBufferString(`{}`)))

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid member, got %d: %s", response.Code, response.Body.String())
	}
	if response.Body.String() != "{\"error\":\"member id and name are required\"}\n" {
		t.Fatalf("unexpected validation response: %s", response.Body.String())
	}
}
