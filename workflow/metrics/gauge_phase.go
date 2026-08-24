package metrics

import (
	"context"

	"go.opentelemetry.io/otel/metric"

	"github.com/argoproj/argo-workflows/v4/util/telemetry"
)

// phaseGauge observes the counts reported by callback, one observation per phase
type phaseGauge struct {
	callback func(ctx context.Context) map[string]int64
	observe  func(ctx context.Context, o metric.Observer, val int64, phase string)
}

func (p *phaseGauge) update(ctx context.Context, o metric.Observer) error {
	phases := p.callback(ctx)
	for phase, val := range phases {
		p.observe(ctx, o, val, phase)
	}
	return nil
}

// addPhaseGauge creates instrument and, when a callback is configured, observes it with that callback
func addPhaseGauge(m *Metrics, instrument telemetry.BuiltinInstrument, gauge phaseGauge) error {
	if err := m.CreateBuiltinInstrument(instrument); err != nil {
		return err
	}
	if gauge.callback == nil {
		return nil
	}
	return m.GetInstrument(instrument.Name()).RegisterCallback(m.Metrics, gauge.update)
}
