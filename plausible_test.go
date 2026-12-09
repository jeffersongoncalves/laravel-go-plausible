package plausible_test

import (
	"html/template"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	plausible "github.com/jeffersongoncalves/laravel-go-plausible"
)

func equal(t *testing.T, got template.HTML, want string) {
	t.Helper()
	if string(got) != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestRendersThePerSiteSnippetFromAnyScriptIDForm(t *testing.T) {
	for _, id := range []string{"pa-AbC1", "pa-AbC1.js", "https://plausible.io/js/pa-AbC1.js"} {
		html := string(plausible.Script(plausible.Settings{
			ScriptID:      new(id),
			Domains:       new("example.com"),
			HostAnalytics: "https://stats.example.com/",
		}, "n"))
		if !strings.HasPrefix(html, `<script nonce="n" async src="https://stats.example.com/js/pa-AbC1.js"></script>`) || !strings.Contains(html, "plausible.init()") {
			t.Fatalf("%s: %s", id, html)
		}
	}
}

func TestFallsBackToTheDataDomainSnippet(t *testing.T) {
	s := plausible.Settings{}.Defaults()
	s.Domains = new("example.com")
	equal(t, plausible.Script(s, ""), `<script defer data-domain="example.com" src="https://plausible.io/js/script.js"></script>`)
	equal(t, plausible.Script(plausible.Settings{}.Defaults(), ""), "")
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := plausible.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, html, "")

	configured := plausible.Settings{ScriptID: new("pa-AbC123"), HostAnalytics: "https://plausible.io"}
	if err := settings.Save(ctx, configured); err != nil {
		t.Fatal(err)
	}
	html, err = plausible.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, html, string(plausible.Script(configured, "n")))
	if html == "" {
		t.Fatal("nothing rendered")
	}
}
