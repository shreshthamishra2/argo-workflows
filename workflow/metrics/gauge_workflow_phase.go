package metrics

import (
	"context"

	"github.com/argoproj/argo-workflows/v4/util/telemetry"
)

// WorkflowPhaseCallback is the function prototype to provide this gauge with the phase of the workflows
type WorkflowPhaseCallback func(ctx context.Context) map[string]int64

func addWorkflowPhaseGauge(_ context.Context, m *Metrics) error {
	// TODO init all phases?
	return addPhaseGauge(m, telemetry.InstrumentGauge, phaseGauge{
		callback: m.callbacks.WorkflowPhase,
		observe:  m.ObserveGauge,
	})
}
