// package: api / startup and shutdown
// type:    wiring
// job:     prepares the platform before schemaf serves (telemetry, dev logging); follows the published values while it serves; ends the engine's sessions and flushes telemetry at shutdown
// limits:  schemaf opens the database and serves HTTP; the data jobs (preseed, first admin, purge) are the core's (core/system.go)
package api

import (
	"cgl/core"
	"context"
	"time"

	"cgl/log"
	"cgl/mail"
	"cgl/telemetry"

	schemafapi "github.com/flocko-motion/schemaf/api"

	"engine/published"
)

// Prepare sets up telemetry and, in development mode, debug logging and the
// kept mail; a schemaf before-serve hook, so it is done before the first
// request.
func Prepare(ctx context.Context) error {
	telemetry.Init(RunningVersion())
	// The admin's models and model table, before the first session starts.
	core.ApplyEngineOverrides(ctx, RunningVersion())

	if schemafapi.DevMode() {
		log.SetDebug(true)
		log.Info("development mode enabled", "debug_logging", true)
		mail.KeepSent()
	}
	return nil
}

// Shutdown runs beside the server, a schemaf service. While the server runs
// it follows the published values, the euro's exchange rate and the models'
// prices, fetched now and once a day in the background. When the server
// stops it ends the engine's sessions and flushes telemetry.
func Shutdown(ctx context.Context) {
	go published.Follow(ctx)
	<-ctx.Done()
	// The server is stopping; the database stays open until the services
	// return, so every session writes its last checkpoint now.
	Engine.Close()
	telemetry.Flush(2 * time.Second)
}
