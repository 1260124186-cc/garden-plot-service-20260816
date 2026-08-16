package transport_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/1260124186-cc/garden-plot-service-20260816/internal/service"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/store"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/transport"
)

func TestHTTPReservationAndUsageReport(t *testing.T) {
	repository := store.NewMemoryRepository()
	handler := transport.NewHandler(service.NewBookingService(repository), service.NewReportService(repository))
	for _, request := range []struct {
		path string
		body string
	}{
		{"/members", `{"id":"m-1","name":"Lin"}`},
		{"/plots", `{"id":"plot-1","label":"Herb Terrace","max_hours":4}`},
		{"/bookings", `{"member_id":"m-1","plot_id":"plot-1","date":"` + time.Now().AddDate(0, 0, 2).Format(time.DateOnly) + `","hours":2}`},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, request.path, bytes.NewBufferString(request.body)))
		if response.Code != http.StatusCreated {
			t.Fatalf("%s: expected 201, got %d (%s)", request.path, response.Code, response.Body.String())
		}
	}
	day := time.Now().AddDate(0, 0, 2).Format(time.DateOnly)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/reports/usage?from="+day+"&to="+day, nil))
	if response.Code != http.StatusOK || !bytes.Contains(response.Body.Bytes(), []byte(`"reserved_hours":2`)) {
		t.Fatalf("unexpected usage report: %d %s", response.Code, response.Body.String())
	}
}
