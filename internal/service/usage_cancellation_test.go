package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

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
