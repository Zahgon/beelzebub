package plugins

import (
	"context"

	"github.com/beelzebub-labs/beelzebub/v3/pkg/plugin"
)

// llmPlugin is the registry adapter for LLMHoneypot.
// It bridges the pkg/plugin.CommandPlugin interface to the internal LLMHoneypot implementation.
type llmPlugin struct{}

func (l *llmPlugin) Metadata() plugin.Metadata {
	_ = "STUB: not implemented"
	return *new(plugin.Metadata)
}

func (l *llmPlugin) Execute(ctx context.Context, req plugin.CommandRequest) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func init() {
	plugin.Register(&llmPlugin{})
}
