package deepq

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/aunum/gold/pkg/v1/common"
	"github.com/aunum/goro/pkg/v1/model"
	g "gorgonia.org/gorgonia"
	"gorgonia.org/tensor"
)

const checkpointVersion = 1

type checkpointTensor struct {
	Shape []int     `json:"shape"`
	Data  []float32 `json:"data"`
}

type checkpoint struct {
	Version int                `json:"version"`
	Epsilon float32            `json:"epsilon"`
	Steps   int                `json:"steps"`
	Weights []checkpointTensor `json:"weights"`
}

// SaveCheckpoint atomically persists the learned policy and exploration state.
// Replay memory is intentionally excluded: it is workload-specific, can be very
// large, and is less useful across independent transfers than learned weights.
func (a *Agent) SaveCheckpoint(path string) error {
	if path == "" {
		return fmt.Errorf("checkpoint path is empty")
	}

	a.lock.Lock()
	data, err := a.checkpointLocked()
	a.lock.Unlock()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create checkpoint directory: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".deepq-checkpoint-*")
	if err != nil {
		return fmt.Errorf("create checkpoint: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	encoder := json.NewEncoder(tmp)
	if err := encoder.Encode(data); err != nil {
		tmp.Close()
		return fmt.Errorf("encode checkpoint: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("sync checkpoint: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close checkpoint: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("replace checkpoint: %w", err)
	}
	return nil
}

// LoadCheckpoint restores learned weights into all three DeepQ policy copies.
func (a *Agent) LoadCheckpoint(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var data checkpoint
	if err := json.NewDecoder(io.LimitReader(f, 64<<20)).Decode(&data); err != nil {
		return fmt.Errorf("decode checkpoint: %w", err)
	}
	if data.Version != checkpointVersion {
		return fmt.Errorf("unsupported checkpoint version %d", data.Version)
	}

	a.lock.Lock()
	defer a.lock.Unlock()
	if err := a.restoreCheckpointLocked(data); err != nil {
		return err
	}
	return nil
}

func (a *Agent) checkpointLocked() (checkpoint, error) {
	policy, ok := a.Policy.(*model.Sequential)
	if !ok {
		return checkpoint{}, fmt.Errorf("checkpoint requires a sequential policy")
	}
	weights, err := checkpointWeights(policy.Learnables())
	if err != nil {
		return checkpoint{}, err
	}
	return checkpoint{Version: checkpointVersion, Epsilon: a.epsilon, Steps: a.steps, Weights: weights}, nil
}

func checkpointWeights(nodes g.Nodes) ([]checkpointTensor, error) {
	weights := make([]checkpointTensor, len(nodes))
	for i, node := range nodes {
		value, ok := node.Value().(*tensor.Dense)
		if !ok {
			return nil, fmt.Errorf("learnable %d is not a float32 dense tensor", i)
		}
		values, ok := value.Data().([]float32)
		if !ok {
			return nil, fmt.Errorf("learnable %d has unsupported data type %T", i, value.Data())
		}
		weights[i] = checkpointTensor{
			Shape: append([]int(nil), node.Shape()...),
			Data:  append([]float32(nil), values...),
		}
	}
	return weights, nil
}

func (a *Agent) restoreCheckpointLocked(data checkpoint) error {
	policy, ok := a.Policy.(*model.Sequential)
	if !ok {
		return fmt.Errorf("checkpoint requires a sequential policy")
	}
	nodes := policy.Learnables()
	if len(nodes) != len(data.Weights) {
		return fmt.Errorf("checkpoint has %d weights, policy expects %d", len(data.Weights), len(nodes))
	}
	for i, node := range nodes {
		weight := data.Weights[i]
		if !sameShape(node.Shape(), weight.Shape) || node.Shape().TotalSize() != len(weight.Data) {
			return fmt.Errorf("checkpoint weight %d has incompatible shape", i)
		}
		value := tensor.New(tensor.WithShape(weight.Shape...), tensor.WithBacking(append([]float32(nil), weight.Data...)))
		if err := g.Let(node, value); err != nil {
			return fmt.Errorf("restore weight %d: %w", i, err)
		}
	}
	// Synchronize the policy's inference graph, then the target and prediction
	// networks, so the first action after a restart uses restored weights.
	if err := policy.CloneLearnablesTo(policy); err != nil {
		return err
	}
	if err := policy.CloneLearnablesTo(a.TargetPolicy.(*model.Sequential)); err != nil {
		return err
	}
	if err := policy.CloneLearnablesTo(a.PredictPolicy.(*model.Sequential)); err != nil {
		return err
	}
	a.epsilon = data.Epsilon
	a.steps = data.Steps
	if schedule, ok := a.Epsilon.(common.MutableSchedule); ok {
		schedule.SetCurrent(data.Epsilon)
	}
	return nil
}

func sameShape(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
