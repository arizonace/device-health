package devicehealth

import (
	"context"
	"testing"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/testutil"
)

func TestComposition(t *testing.T) {
	logger := testutil.NewCaptureLogger()
	settingsProvider := testutil.NewAppTestSettingsProvider()
	ctx := context.Background()
	store := testutil.NewAppTestStore()
	service, err := app.NewService(store, settingsProvider, nil)
	if err != nil {
		t.Fatal(err)
	}
	err = composition(ctx, logger, settingsProvider, store, service)
	if err != nil {
		t.Errorf("Error [%v] checking composition.", err)
	}
}
