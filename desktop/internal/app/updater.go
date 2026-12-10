package app

import (
	"context"
	"errors"

	"github.com/egoist/mygo"
)

// realUpdater binds the About page to MyGo's signed updater. Builds without
// an update feed say so; they never pretend to be up to date.
type realUpdater struct{}

func (realUpdater) Check(ctx context.Context, current string) (UpdateResult, error) {
	result := UpdateResult{Current: current}
	if !mygo.Updater.Enabled() {
		return result, nil
	}
	result.Configured = true
	update, err := mygo.Updater.Check(ctx)
	if errors.Is(err, mygo.ErrUpdatesDisabled) {
		result.Configured = false
		return result, nil
	}
	if err != nil {
		return result, err
	}
	if update == nil {
		result.Latest = current
		return result, nil
	}
	result.Latest = update.Version
	result.Available = true
	return result, nil
}
