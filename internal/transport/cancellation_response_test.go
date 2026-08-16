package transport_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/1260124186-cc/garden-plot-service-20260816/internal/domain"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/service"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/store"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/transport"
)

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
