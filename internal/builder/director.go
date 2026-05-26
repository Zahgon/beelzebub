package builder

import (
	"github.com/beelzebub-labs/beelzebub/v3/internal/parser"
	"github.com/beelzebub-labs/beelzebub/v3/internal/tracer"
)

type Director struct {
	builder *Builder
}

func NewDirector(builder *Builder) *Director { _ = "STUB: not implemented"; return nil }

func (d *Director) BuildBeelzebub(beelzebubCoreConfigurations *parser.BeelzebubCoreConfigurations, beelzebubServicesConfiguration []parser.BeelzebubServiceConfiguration) (*Builder, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *Director) standardOutStrategy(event tracer.Event) { _ = "STUB: not implemented"; return }

func (d *Director) beelzebubCloudStrategy(event tracer.Event) { _ = "STUB: not implemented"; return }

func (d *Director) rabbitMQTraceStrategy(event tracer.Event) { _ = "STUB: not implemented"; return }
