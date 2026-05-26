package plugins

import (
	"github.com/beelzebub-labs/beelzebub/v3/internal/parser"
	"github.com/beelzebub-labs/beelzebub/v3/pkg/plugin"
)

// MessagesToPlugin converts internal plugin.Message slice to pkg/plugin format.
func MessagesToPlugin(messages []Message) []plugin.Message { _ = "STUB: not implemented"; return nil }

// MessagesFromPlugin converts pkg/plugin messages to the internal format.
func MessagesFromPlugin(messages []plugin.Message) []Message { _ = "STUB: not implemented"; return nil }

// ConfigFromServiceConf builds a plugin.Config from a service configuration.
func ConfigFromServiceConf(servConf parser.BeelzebubServiceConfiguration) plugin.Config {
	_ = "STUB: not implemented"
	return *new(plugin.Config)
}
