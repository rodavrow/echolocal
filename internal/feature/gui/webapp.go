//go:build !board_biscuit

package gui

import (
	"github.com/ygelfand/libcountertop/pkg/display/screens"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"

	"github.com/ygelfand/echolocal/internal/feature/apps"
	featurewebapp "github.com/ygelfand/echolocal/internal/feature/webapp"
)

func extendWebApp(_ *widgets.UI, o *screens.Options, _ func() *screens.App) {
	web := featurewebapp.Get()
	apps.Get().Add(web.App())
	o.Views = append(o.Views, web.Screen)
}
