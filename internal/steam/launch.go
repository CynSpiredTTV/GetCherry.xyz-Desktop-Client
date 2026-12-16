package steam

import (
	"net/url"
	"strings"
)

// ScenarioURL is the link that has Steam open KovaaK's on one scenario, in challenge mode.
func ScenarioURL(name string) string {
	// QueryEscape writes a space as "+", which KovaaK's reads literally; a real "+" is already %2B by then
	escaped := strings.ReplaceAll(url.QueryEscape(name), "+", "%20")
	return "steam://run/824270/?action=jump-to-scenario;name=" + escaped + ";mode=challenge"
}
