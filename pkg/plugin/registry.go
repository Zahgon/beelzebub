package plugin

import (
	"sync"
)

var (
	mu       sync.RWMutex
	registry = make(map[string]Plugin)
)

// Register adds a plugin to the global registry.
// It panics if a plugin with the same name has already been registered.
// Call Register from an init() function so registration is automatic on import.
func Register(p Plugin) { _ = "STUB: not implemented"; return }

// Get retrieves a plugin by name.
func Get(name string) (Plugin, bool) { _ = "STUB: not implemented"; return *new(Plugin), false }

// GetCommand retrieves a CommandPlugin by name.
// Returns (nil, false) if the name is unknown or the plugin is not a CommandPlugin.
func GetCommand(name string) (CommandPlugin, bool) {
	_ = "STUB: not implemented"
	return *new(CommandPlugin), false
}

// GetHTTP retrieves an HTTPPlugin by name.
// Returns (nil, false) if the name is unknown or the plugin is not an HTTPPlugin.
func GetHTTP(name string) (HTTPPlugin, bool) {
	_ = "STUB: not implemented"
	return *new(HTTPPlugin), false
}

// List returns the metadata for all registered plugins, sorted by name.
func List() []Metadata { _ = "STUB: not implemented"; return nil }
