//go:build !board_biscuit

// Package webapp opens one configured web page, such as a self-hosted service, full screen from
// the apps, in the cast engine.
package webapp

import (
	"sync"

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

// componentWebApp publishes the web app's settings to Home Assistant at start. Its entities come
// from the embedded App: the registry lists only components that implement Entities.
type componentWebApp struct{ *webapp.App }

var (
	_ sharedcomponent.Entities                = componentWebApp{}
	_ sharedcomponent.Restorer[config.Config] = componentWebApp{}
)

func (c componentWebApp) Restore(cfg config.Config) { c.App.Restore(cfg.WebApp) }

func init() {
	component.Register(
		sharedcomponent.Network,
		func() componentWebApp { return componentWebApp{Get()} },
		component.Needs(board.Panel),
	)
}
