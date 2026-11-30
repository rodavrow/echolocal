//go:build !board_biscuit

package gui

import (
	"github.com/ygelfand/libcountertop/pkg/display/screens"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"

	"github.com/ygelfand/echolocal/internal/feature/apps"
	featurestreamhub "github.com/ygelfand/echolocal/internal/feature/streamhub"
)

func extendStreamHub(_ *widgets.UI, o *screens.Options, _ func() *screens.App) {
	tv := featurestreamhub.App()
	apps.Get().Add(tv.App())
	o.Views = append(o.Views, tv.Screen)
	o.VideoLayers = append(o.VideoLayers, tv.VideoLayer)
}
