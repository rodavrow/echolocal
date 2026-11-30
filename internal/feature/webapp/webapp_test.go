//go:build !board_biscuit

package webapp

import (
	"testing"

	sharedshell "github.com/ygelfand/libcountertop/pkg/display/shell"
	"github.com/ygelfand/libcountertop/pkg/display/webapp"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"
)

type section struct{ v schema.WebApp }

func (s *section) Read() schema.WebApp { return s.v }

func (s *section) Update(f func(*schema.WebApp)) error {
	f(&s.v)
	return nil
}

// Regression: the component listed no entities, so Home Assistant never showed the web app's
// address, name, icon or zoom (0.0.17-dev.1796030130).
func TestComponentGivesHomeAssistantTheWebAppSettings(t *testing.T) {
	app := webapp.New(webapp.Options{
		Shell:    sharedshell.New(),
		Settings: &section{v: schema.DefaultWebApp()},
	})

	got := len(componentWebApp{app}.Entities())

	if want := len(app.Settings().Entities()); got != want || got == 0 {
		t.Fatalf("component entities = %d, want the web app's %d settings", got, want)
	}
}
