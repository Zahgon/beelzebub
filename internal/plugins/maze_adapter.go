package plugins

import (
	"net/http"

	"github.com/beelzebub-labs/beelzebub/v3/pkg/plugin"
)

// mazePlugin is the registry adapter for MazeHoneypot.
// It implements plugin.HTTPPlugin so the HTTP strategy can dispatch to it
// via the registry instead of hardcoded string checks.
type mazePlugin struct{}

func (m *mazePlugin) Metadata() plugin.Metadata {
	_ = "STUB: not implemented"
	return *new(plugin.Metadata)
}

func (m *mazePlugin) HandleHTTP(r *http.Request) plugin.HTTPResponse {
	_ = "STUB: not implemented"
	return *

	// Config values (ServerVersion, ServerName) are injected at dispatch time
	// by the HTTP strategy using the service configuration, so they are not
	// available here. The HTTP strategy sets them on a fresh MazeHoneypot
	// directly when it needs configuration-aware behaviour.
	new(plugin.HTTPResponse)
}

func init() {
	plugin.Register(&mazePlugin{})
}
