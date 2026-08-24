package metrics

import (
	"context"

	"github.com/argoproj/argo-workflows/v4/util/telemetry"
)

// PodPhaseCallback is the function prototype to provide this gauge with the phase of the pods
type PodPhaseCallback func(ctx context.Context) map[string]int64

func addPodPhaseGauge(_ context.Context, m *Metrics) error {
	return addPhaseGauge(m, telemetry.InstrumentPodsGauge, phaseGauge{
		callback: m.callbacks.PodPhase,
		observe:  m.ObservePodsGauge,
	})
}
