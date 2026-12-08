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
		result.Notes = "此构建未配置更新源；请由发行方配置 mygo.json 的 updates 后重新构建。"
		return result, nil
	}
	result.Configured = true
	update, err := mygo.Updater.Check(ctx)
	if errors.Is(err, mygo.ErrUpdatesDisabled) {
		result.Configured = false
		result.Notes = "此构建未配置更新源。"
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
	result.Notes = update.Notes
	return result, nil
}
