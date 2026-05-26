package TELNET

import (
	"net"

	"github.com/beelzebub-labs/beelzebub/v3/internal/historystore"
	"github.com/beelzebub-labs/beelzebub/v3/internal/parser"
	"github.com/beelzebub-labs/beelzebub/v3/internal/tracer"
)

// Telnet IAC (Interpret As Command) constants
const (
	IAC               = 255 // Interpret As Command
	DO                = 253 // Do perform option
	DONT              = 254 // Don't perform option
	WILL              = 251 // Will perform option
	WONT              = 252 // Won't perform option
	SB                = 250 // Subnegotiation Begin
	SE                = 240 // Subnegotiation End
	ECHO              = 1   // Echo option
	SUPPRESS_GO_AHEAD = 3   // Suppress Go Ahead option
)

type TelnetStrategy struct {
	Sessions *historystore.HistoryStore
}

func (telnetStrategy *TelnetStrategy) Init(servConf parser.BeelzebubServiceConfiguration, tr tracer.Tracer) error {
	_ = "STUB: not implemented"
	return nil
}

// Set deadline timeout

func handleTelnetConnection(conn net.Conn, servConf parser.BeelzebubServiceConfiguration, tr tracer.Tracer, telnetStrategy *TelnetStrategy) {
	_ = "STUB: not implemented"
	return
}

// Drain any unsolicited client negotiation requests

// Authentication phase

// Send password prompt with echo suppression

// Re-enable echo

// Trace authentication attempt

// Validate password

// Session phase - authenticated

// Load history for LLM context

// Interactive command loop

// Display prompt (no newline - user types on same line)

// Read command from user

// Handle exit command

// Match command against regexes

// Plugin dispatch via registry

// Store command and response in history

// Send response to client

// Trace interaction event

// Found match, exit command loop

// If no command matched, send "command not found"

// Still trace the interaction even for unmatched commands

// Trace session end

func negotiateTelnet(conn net.Conn) {
	_ = "STUB: not implemented"
	// Minimal telnet negotiation
	// Don't send WILL ECHO or SUPPRESS_GO_AHEAD, let client stay in NVT line mode
	// WILL ECHO is only used during password phase to hide input
	return
}

func readLine(conn net.Conn) (string, error) {
	_ = "STUB: not implemented"
	// Read one byte at a time until we get a newline
	return "", nil
}

// Skip IAC (Interpret As Command) sequences

// Subnegotiation: skip until IAC SE

// discard option byte

// Check for newline

// Only keep printable ASCII and tab, skip control bytes

func buildPrompt(user string, serverName string) string { _ = "STUB: not implemented"; return "" }
