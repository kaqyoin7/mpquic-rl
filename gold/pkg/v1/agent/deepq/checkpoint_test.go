package deepq

import (
	"path/filepath"
	"testing"

	agentv1 "github.com/aunum/gold/pkg/v1/agent"
	"github.com/aunum/gold/pkg/v1/common"
	modelv1 "github.com/aunum/goro/pkg/v1/model"
	"github.com/stretchr/testify/require"
	g "gorgonia.org/gorgonia"
	"gorgonia.org/tensor"
)

func TestCheckpointRoundTrip(t *testing.T) {
	original, err := NewAgent(checkpointTestConfig())
	require.NoError(t, err)

	policy := original.Policy.(*modelv1.Sequential)
	firstWeight := policy.Learnables()[0].Value().(*tensor.Dense).Data().([]float32)
	firstWeight[0] = 42.5
	original.epsilon = 0.4
	original.steps = 73

	path := filepath.Join(t.TempDir(), "agent.json")
	require.NoError(t, original.SaveCheckpoint(path))

	restored, err := NewAgent(checkpointTestConfig())
	require.NoError(t, err)
	require.NoError(t, restored.LoadCheckpoint(path))

	restoredWeight := restored.Policy.(*modelv1.Sequential).Learnables()[0].Value().(*tensor.Dense).Data().([]float32)
	require.Equal(t, firstWeight, restoredWeight)
	require.Equal(t, original.steps, restored.steps)
	require.InDelta(t, original.epsilon, restored.epsilon, 1e-6)
	require.InDelta(t, 0.36, restored.Epsilon.Value(), 1e-6)
}

func TestCheckpointRejectsIncompatibleWeights(t *testing.T) {
	agent, err := NewAgent(checkpointTestConfig())
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), "agent.json")
	require.NoError(t, agent.SaveCheckpoint(path))

	other, err := NewAgent(&AgentConfig{
		Base: agentv1.NewBase("checkpoint-test-different-shape"),
		Hyperparameters: &Hyperparameters{
			Epsilon:           common.NewDecaySchedule(0.9, 1, 0),
			Gamma:             0.5,
			UpdateTargetSteps: 5,
			BufferSize:        100,
		},
		PolicyConfig: checkpointTestPolicyConfig(),
		StateShape:   []int{1, 5},
		ActionShape:  []int{1, 2},
	})
	require.NoError(t, err)
	require.Error(t, other.LoadCheckpoint(path))
}

func checkpointTestConfig() *AgentConfig {
	return &AgentConfig{
		Base: agentv1.NewBase("checkpoint-test"),
		Hyperparameters: &Hyperparameters{
			Epsilon:           common.NewDecaySchedule(0.9, 1, 0),
			Gamma:             0.5,
			UpdateTargetSteps: 5,
			BufferSize:        100,
		},
		PolicyConfig: checkpointTestPolicyConfig(),
		StateShape:   []int{1, 4},
		ActionShape:  []int{1, 2},
	}
}

func checkpointTestPolicyConfig() *PolicyConfig {
	return &PolicyConfig{
		Loss:         modelv1.MSE,
		Optimizer:    g.NewAdamSolver(g.WithLearnRate(0.0005)),
		LayerBuilder: DefaultFCLayerBuilder,
		BatchSize:    1,
		Track:        false,
	}
}
