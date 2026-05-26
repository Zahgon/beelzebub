package MCP

import (
	"github.com/beelzebub-labs/beelzebub/v3/internal/parser"
	"github.com/beelzebub-labs/beelzebub/v3/internal/tracer"
)

type remoteAddrCtxKey struct{}

type MCPStrategy struct {
}

func (mcpStrategy *MCPStrategy) Init(servConf parser.BeelzebubServiceConfiguration, tr tracer.Tracer) error {
	_ = "STUB: not implemented"
	return nil
}

// Add tool annotations if configured
