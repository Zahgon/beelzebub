package builder

import (
	"os"

	"github.com/beelzebub-labs/beelzebub/v3/internal/parser"
	"github.com/beelzebub-labs/beelzebub/v3/internal/tracer"

	amqp "github.com/rabbitmq/amqp091-go"
)

const RabbitmqQueueName = "event"

type Builder struct {
	beelzebubServicesConfiguration []parser.BeelzebubServiceConfiguration
	beelzebubCoreConfigurations    *parser.BeelzebubCoreConfigurations
	traceStrategy                  tracer.Strategy
	rabbitMQChannel                *amqp.Channel
	rabbitMQConnection             *amqp.Connection
	logsFile                       *os.File
}

func (b *Builder) setTraceStrategy(traceStrategy tracer.Strategy) {
	_ = "STUB: not implemented"
	return
}

func (b *Builder) buildLogger(configurations parser.Logging) error {
	_ = "STUB: not implemented"
	return nil
}

func (b *Builder) buildRabbitMQ(rabbitMQURI string) error { _ = "STUB: not implemented"; return nil }

//creates a queue if it doesn't already exist, or ensures that an existing queue matches the same parameters.

func (b *Builder) Close() error {
	_ = "STUB: not implemented"
	// Close log file if it was opened
	return nil
}

// Close RabbitMQ connections

func (b *Builder) Run() error { _ = "STUB: not implemented"; return nil }

// Init Prometheus openmetrics

// Init Protocol strategies

// Init Tracer strategies, and set the trace strategy default HTTP

func (b *Builder) build() *Builder { _ = "STUB: not implemented"; return nil }

func NewBuilder() *Builder { _ = "STUB: not implemented"; return nil }
