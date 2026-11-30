//go:build !board_biscuit

package shell

import (
	"sync"

	"github.com/ygelfand/libcountertop/pkg/display/widgets"

	"github.com/ygelfand/echolocal/internal/config"
)

// UI is the screens' look. Features whose views sit on the screens, such as the web app, share it
// with the GUI: it carries the on-screen keyboard's place and the pressed state.
var UI = sync.OnceValue(func() *widgets.UI { return widgets.NewUI(config.ScreenSection) })
