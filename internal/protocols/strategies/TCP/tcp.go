package TCP

import (
	"net"

	"github.com/beelzebub-labs/beelzebub/v3/internal/historystore"
	"github.com/beelzebub-labs/beelzebub/v3/internal/parser"
	"github.com/beelzebub-labs/beelzebub/v3/internal/tracer"
)

type TCPStrategy struct {
	Sessions *historystore.HistoryStore
}

func (tcpStrategy *TCPStrategy) Init(servConf parser.BeelzebubServiceConfiguration, tr tracer.Tracer) error {
	_ = "STUB: not implemented"
	return nil
}

func handleTCPConnection(conn net.Conn, servConf parser.BeelzebubServiceConfiguration, tr tracer.Tracer, tcpStrategy *TCPStrategy) {
	_ = "STUB: not implemented"
	return
}

// Send banner if configured

// Backward compatibility: if no commands configured, use legacy behavior

// Interactive session mode

// Load history for LLM context

// Interactive command loop

// Match command against regexes

// Plugin dispatch via registry

// Store command and response in history

// Send response to client

// Trace interaction event

// If no command matched

// Trace session end
