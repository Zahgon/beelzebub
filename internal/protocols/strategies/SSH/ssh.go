package SSH

import (
	"github.com/beelzebub-labs/beelzebub/v3/internal/historystore"
	"github.com/beelzebub-labs/beelzebub/v3/internal/parser"
	"github.com/beelzebub-labs/beelzebub/v3/internal/tracer"
)

type SSHStrategy struct {
	Sessions *historystore.HistoryStore
}

func (sshStrategy *SSHStrategy) Init(servConf parser.BeelzebubServiceConfiguration, tr tracer.Tracer) error {
	_ = "STUB: not implemented"
	return nil
}

// Inline SSH command

// Append the new entries to the store.

// Inner range over commands.

func buildPrompt(user string, serverName string) string { _ = "STUB: not implemented"; return "" }
