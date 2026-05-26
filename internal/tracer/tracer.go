// Package tracer is responsible for tracing the events that occur in the honeypots
package tracer

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

const Workers = 5

type Event struct {
	DateTime        string
	RemoteAddr      string
	Protocol        string
	Command         string
	CommandOutput   string
	Status          string
	Msg             string
	ID              string
	Environ         string
	User            string
	Password        string
	Client          string
	Headers         string
	HeadersMap      map[string][]string
	Cookies         string
	UserAgent       string
	HostHTTPRequest string
	Body            string
	HTTPMethod      string
	RequestURI      string
	Description     string
	SourceIp        string
	SourcePort      string
	TLSServerName   string
	Handler         string
}

type (
	Protocol int
	Status   int
)

const (
	HTTP Protocol = iota
	SSH
	TCP
	MCP
	TELNET
)

func (protocol Protocol) String() string { _ = "STUB: not implemented"; return "" }

// ProtocolFromString converts a lowercase protocol name to its Protocol constant.
func ProtocolFromString(s string) (Protocol, bool) {
	_ = "STUB: not implemented"
	return *new(Protocol), false
}

const (
	Start Status = iota
	End
	Stateless
	Interaction
)

func (status Status) String() string { _ = "STUB: not implemented"; return "" }

type Strategy func(event Event)

type Tracer interface {
	TraceEvent(event Event)
}

type tracer struct {
	strategy          Strategy
	eventsChan        chan Event
	eventsTotal       prometheus.Counter
	eventsSSHTotal    prometheus.Counter
	eventsTCPTotal    prometheus.Counter
	eventsHTTPTotal   prometheus.Counter
	eventsMCPTotal    prometheus.Counter
	eventsTelnetTotal prometheus.Counter

	strategyMutex sync.RWMutex
}

var lock = &sync.Mutex{}
var singleton *tracer

func GetInstance(defaultStrategy Strategy) *tracer { _ = "STUB: not implemented"; return nil }

// This is to prevent expensive lock operations every time the GetInstance method is called

func (tracer *tracer) SetStrategy(strategy Strategy) { _ = "STUB: not implemented"; return }

func (tracer *tracer) GetStrategy() Strategy { _ = "STUB: not implemented"; return *new(Strategy) }

func (tracer *tracer) TraceEvent(event Event) { _ = "STUB: not implemented"; return }

func (tracer *tracer) updatePrometheusCounters(protocol string) { _ = "STUB: not implemented"; return }
