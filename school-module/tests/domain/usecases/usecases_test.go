package usecases

import (
	"context"
	"testing"

	"github.com/colibriproject-dev/colibri-sdk-go/pkg/base/logging"
	"github.com/colibriproject-dev/colibri-sdk-go/pkg/base/monitoring"
	"github.com/colibriproject-dev/colibri-sdk-go/pkg/base/observer"
)

var (
	ctx       = context.Background()
	exists    = true
	notExists = false
)

func TestMain(m *testing.M) {
	logging.Initialize()
	observer.Initialize()
	monitoring.Initialize()

	m.Run()
}
