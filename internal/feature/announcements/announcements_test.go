package announcements

import (
	"testing"

	"github.com/ygelfand/libcountertop/pkg/settings/schema"
)

type wakeSection struct{ wake schema.Wake }

func (s *wakeSection) Read() schema.Wake                  { return s.wake }
func (s *wakeSection) Update(fn func(*schema.Wake)) error { fn(&s.wake); return nil }

func TestAnnouncementsStayOffTheAvatarOnANewDevice(t *testing.T) {
	a := build(&wakeSection{wake: schema.DefaultWake()}, nil)

	if a.Avatar() {
		t.Fatal("a new device speaks announcements through the avatar")
	}
}

func TestTheAvatarSwitchIsSavedInTheWakeSettings(t *testing.T) {
	section := &wakeSection{wake: schema.DefaultWake()}
	a := build(section, nil)

	if err := a.AvatarSwitch().Set(true); err != nil {
		t.Fatalf("switching the avatar on: %v", err)
	}

	if !section.wake.AvatarAnnouncements || !a.Avatar() {
		t.Fatalf("saved %v, reads %v, want both on", section.wake.AvatarAnnouncements, a.Avatar())
	}
}

func TestTheAvatarSwitchLeavesAnimationAlone(t *testing.T) {
	section := &wakeSection{wake: schema.DefaultWake()}
	a := build(section, nil)

	if err := a.AvatarSwitch().Set(true); err != nil {
		t.Fatalf("switching the avatar on: %v", err)
	}

	if !section.wake.AnimateAnnouncements || !a.Animated() {
		t.Fatal("switching the avatar turned animated announcements off")
	}
}
