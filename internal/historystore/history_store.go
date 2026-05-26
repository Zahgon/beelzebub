package historystore

import (
	"sync"
	"time"

	"github.com/beelzebub-labs/beelzebub/v3/internal/plugins"
)

var (
	MaxHistoryAge   = 60 * time.Minute
	CleanerInterval = 1 * time.Minute
)

// HistoryStore is a thread-safe structure for storing Messages used to build LLM Context.
type HistoryStore struct {
	sync.RWMutex
	sessions map[string]HistoryEvent
	done     chan struct{}
}

// HistoryEvent is a container for storing messages
type HistoryEvent struct {
	LastSeen time.Time
	Messages []plugins.Message
}

// NewHistoryStore returns a prepared HistoryStore
func NewHistoryStore() *HistoryStore { _ = "STUB: not implemented"; return nil }

// HasKey returns true if the supplied key exists in the map.
func (hs *HistoryStore) HasKey(key string) bool { _ = "STUB: not implemented"; return false }

// Query returns the value stored at the map
func (hs *HistoryStore) Query(key string) []plugins.Message { _ = "STUB: not implemented"; return nil }

// Append will add the slice of Mesages to the entry for the key.
// If the map has not yet been initalised, then a new map is created.
func (hs *HistoryStore) Append(key string, message ...plugins.Message) {
	_ = "STUB: not implemented"
	return
}

// In the unexpected case that the map has not yet been initalised, create it.

// HistoryCleaner starts a background goroutine that periodically removes records
// from the HistoryStore that are older than MaxHistoryAge. Call Close to stop it.
func (hs *HistoryStore) HistoryCleaner() { _ = "STUB: not implemented"; return }

// Close stops the HistoryCleaner goroutine. It is safe to call multiple times.
func (hs *HistoryStore) Close() { _ = "STUB: not implemented"; return }
