// Package plausible renders the Plausible Analytics script for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same plausible group as the PHP package.
// [Render] returns the HTML for your layout, [Script] renders given settings.
package plausible

import (
	"context"
	"fmt"
	"html/template"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the plausible settings group.
type Settings struct {
	// Domains is the data-domain of the legacy snippet (comma-separated).
	Domains       *string `json:"domains"`
	HostAnalytics string  `json:"host_analytics"`
	// ScriptID is the per-site script id from Plausible's current snippet (pa-XXXX, pa-XXXX.js or
	// the full script URL). When set, the new snippet is rendered instead of the legacy one.
	ScriptID *string `json:"script_id"`
}

// Group is the settings group, the same as the PHP package's.
func (Settings) Group() string { return "plausible" }

// Defaults are the PHP settings migration's values, used for properties without a row.
func (Settings) Defaults() Settings {
	return Settings{HostAnalytics: "https://plausible.io"}
}

// Script returns the Plausible snippet: the per-site one with a script ID, else the data-domain one, else "".
// nonce is the CSP nonce, "" for none.
func Script(s Settings, nonce string) template.HTML {
	host := e(strings.TrimRight(s.HostAnalytics, "/"))
	n := nonceAttribute(nonce)
	if id := strings.TrimSpace(deref(s.ScriptID)); id != "" {
		id = strings.TrimSuffix(id[strings.LastIndexAny(id, `/\`)+1:], ".js")
		return template.HTML(fmt.Sprintf(`<script%s async src="%s/js/%s.js"></script>
<script%s>
    window.plausible=window.plausible||function(){(plausible.q=plausible.q||[]).push(arguments)},plausible.init=plausible.init||function(i){plausible.o=i||{}};
    plausible.init()
</script>`, n, host, e(id), n))
	}
	if domains := deref(s.Domains); domains != "" {
		return template.HTML(fmt.Sprintf(`<script%s defer data-domain="%s" src="%s/js/script.js"></script>`, n, e(domains), host))
	}
	return ""
}

// Render is [Script] with the stored settings and the request's CSP nonce ([vite.CSPNonce], set by
// e.g. laravel-go-security-headers). It fails when the settings can't be read.
func Render(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, vite.CSPNonce(ctx)), nil
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// e HTML-escapes text for content and quoted attributes, like Blade's {{ }}.
func e(text string) string { return htmlEscaper.Replace(text) }

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + e(nonce) + `"`
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
