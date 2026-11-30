//go:build !board_biscuit

// Package streamhub plays an E2StreamHub server's satellite TV channels natively, with its own
// channel list and guide.
package streamhub

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/audio/resample"
	"github.com/ygelfand/libcountertop/pkg/display/streamhubapp"
	"github.com/ygelfand/libcountertop/pkg/display/video"
	"github.com/ygelfand/libcountertop/pkg/media/playback"
	"github.com/ygelfand/libcountertop/pkg/media/streamhub"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"

	"github.com/ygelfand/echolocal/internal/board"
	"github.com/ygelfand/echolocal/internal/component"
	"github.com/ygelfand/echolocal/internal/config"
	"github.com/ygelfand/echolocal/internal/feature/playout"
	"github.com/ygelfand/echolocal/internal/feature/product"
	"github.com/ygelfand/echolocal/internal/feature/shell"
	"github.com/ygelfand/echolocal/internal/hardware/display"
	"github.com/ygelfand/echolocal/internal/hardware/speaker"
)

var get = sync.OnceValue(func() *streamhub.Service {
	return streamhub.Build(product.Get(), config.StreamHubSection, streamhub.PlayerOptions{
		Output: playout.New(),
		Target: func() playback.Target {
			return video.Target(display.Get(), component.Board().MaxFPS)
		},
		Resample: func(from int) func([]int16) []int16 {
			return resample.NewRational(from, speaker.Rate, speaker.Channels).Run
		},
	})
})

// Get is the service: the server's account, its channels and guide, and the player.
func Get() *streamhub.Service { return get() }

// App is the Satellite TV app on the screens. It lives here rather than in the GUI so that the
// settings' Connected services page can open its settings page too.
var App = sync.OnceValue(func() *streamhubapp.App {
	return streamhubapp.New(streamhubapp.Options{
		UI:        shell.UI(),
		Shell:     shell.Get(),
		StreamHub: Get(),
		Clock24:   func() bool { return config.Get().Screen.Hours == schema.TwentyFourHour },
		Redraw:    func() { shell.Get().Redraw() },
	})
})

// componentService gives Home Assistant the server, username and password settings and publishes
// their values at start.
type componentService struct{ *streamhub.Service }

var (
	_ sharedcomponent.Entities                = componentService{}
	_ sharedcomponent.Restorer[config.Config] = componentService{}
)

func (s componentService) Restore(c config.Config) { s.Service.Restore(c.StreamHub) }

func init() {
	component.Register(
		sharedcomponent.Network,
		func() componentService { return componentService{Get()} },
		component.Needs(board.Panel),
	)
}
