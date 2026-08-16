package store_test

import (
	"context"
	"testing"

	"github.com/1260124186-cc/garden-plot-service-20260816/internal/store"
)

func TestMissingPlotIsNotReportedAsPresent(t *testing.T) {
	_, found, err := store.NewMemoryRepository().FindPlot(context.Background(), "missing")
	if err != nil {
		t.Fatal(err)
	}
	if found {
		t.Fatal("missing plot must not be reported as present")
	}
}
