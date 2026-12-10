package core

import (
	"time"

	"cherry-desktop/internal/update"
)

// watchUpdates looks for a newer version at the start and every few hours after, for as long as the app runs.
// A look that fails is only logged, and tried again sooner.
func (c *Core) watchUpdates() {
	defer c.wg.Done()
	for {
		wait := c.o.UpdateEvery
		latest, err := update.Latest(c.ctx, c.o.UpdateURL)
		switch {
		case c.ctx.Err() != nil:
			return
		case err != nil:
			c.o.Log.Info("version check: %v", err)
			wait = min(wait, 30*time.Minute)
		default:
			found := ""
			if older(c.o.Version, latest) {
				found = latest
			}
			c.mu.Lock()
			c.newVersion = found
			c.mu.Unlock()
			c.emit()
		}
		select {
		case <-c.ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}
