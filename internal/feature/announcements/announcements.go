// Package announcements shows speech Home Assistant pushes to the device as a reply.
package announcements

import (
	"sync"

	sharedannouncements "github.com/ygelfand/libcountertop/pkg/assistant/announcements"
	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"
	"github.com/ygelfand/libcountertop/pkg/settings/storage"

	"github.com/ygelfand/echolocal/internal/component"
	"github.com/ygelfand/echolocal/internal/config"
	"github.com/ygelfand/echolocal/internal/feature/avatar"
	"github.com/ygelfand/echolocal/internal/feature/wakeword"
)

func init() {
	component.Register(sharedcomponent.Device, Get, sharedcomponent.Order(25))
}

var Get = sync.OnceValue(func() *sharedannouncements.Announcements {
	// Opening the avatar early hides the second LiveTalking needs to start.
	a := build(config.WakeSection, avatar.Chosen)
	component.Settings.Add(a.Controls())
	return a
})

// build keeps both announcement switches, Animate announcements and Avatar for announcements,
// in the wake settings.
func build(
	wake storage.Section[schema.Wake],
	chosen func(slot int, on bool),
) *sharedannouncements.Announcements {
	writer := schema.NewAnnouncementsWriter(wake)
	return sharedannouncements.New(sharedannouncements.Options{
		Slots:      wakeword.Slots,
		Read:       func() bool { return wake.Read().AnimateAnnouncements },
		Save:       writer.Animate,
		ReadAvatar: func() bool { return wake.Read().AvatarAnnouncements },
		SaveAvatar: writer.Avatar,
		Chosen:     chosen,
	})
}
