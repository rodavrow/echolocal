//go:build !board_biscuit

package streamhub

import (
	"net/http"
	"testing"

	"github.com/ygelfand/libcountertop/pkg/media/streamhub"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"
)

type section struct{ v schema.StreamHub }

func (s *section) Read() schema.StreamHub { return s.v }

func (s *section) Update(f func(*schema.StreamHub)) error {
	f(&s.v)
	return nil
}

// The registry offers Home Assistant only the entities of components that implement Entities;
// the web app once missed this and showed no settings in Home Assistant.
func TestComponentGivesHomeAssistantTheServerSettings(t *testing.T) {
	hub := streamhub.New(streamhub.Options{Settings: &section{}, HTTP: &http.Client{}})

	got := len(componentService{hub}.Entities())

	if want := len(hub.Settings().Entities()); got != want || got == 0 {
		t.Fatalf("component entities = %d, want the service's %d settings", got, want)
	}
}
