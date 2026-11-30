//go:build !board_biscuit

// Package webapp opens one configured web page, such as a self-hosted service, full screen from
// the apps, in the cast engine.
package webapp

import (
	"sync"

	esphome "github.com/ygelfand/go-esphome-device"
	"github.com/ygelfand/libcountertop/pkg/display/webapp"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"

	"github.com/ygelfand/echolocal/internal/board"
	"github.com/ygelfand/echolocal/internal/component"
	"github.com/ygelfand/echolocal/internal/config"
	"github.com/ygelfand/echolocal/internal/feature/chromecast"
	"github.com/ygelfand/echolocal/internal/feature/product"
	"github.com/ygelfand/echolocal/internal/feature/shell"
)

var get = sync.OnceValue(func() *webapp.App {
	return webapp.Build(
		product.Get(),
		config.WebAppSection,
		chromecast.Engine(),
		shell.UI(),
		shell.Get(),
	)
})

func Get() *webapp.App { return get() }

// componentWebApp gives Home Assistant the web app's settings as entities and publishes their
// values at start. The registry lists only the entities of components that implement Entities.
type componentWebApp struct{ *webapp.App }

var (
	_ sharedcomponent.Entities                = componentWebApp{}
	_ sharedcomponent.Restorer[config.Config] = componentWebApp{}
)

func (c componentWebApp) Entities() []esphome.Entity { return c.App.Settings().Entities() }

func (c componentWebApp) Restore(cfg config.Config) { c.App.Restore(cfg.WebApp) }

func init() {
	component.Register(
		sharedcomponent.Network,
		func() componentWebApp { return componentWebApp{Get()} },
		component.Needs(board.Panel),
	)
}
