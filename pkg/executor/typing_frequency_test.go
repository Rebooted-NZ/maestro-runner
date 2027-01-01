package executor

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/devicelab-dev/maestro-runner/pkg/core"
	"github.com/devicelab-dev/maestro-runner/pkg/flow"
	"github.com/devicelab-dev/maestro-runner/pkg/report"
)

type typingMockDriver struct {
	*mockDriver
	frequencies []int
}

func (d *typingMockDriver) SetTypingFrequency(frequency int) error {
	d.frequencies = append(d.frequencies, frequency)
	return nil
}

func runTypingFlow(t *testing.T, driver *mockDriver, frequency int, steps ...flow.Step) *RunResult {
	t.Helper()
	runner := New(driver, RunnerConfig{
		OutputDir:       t.TempDir(),
		Artifacts:       ArtifactNever,
		Device:          report.Device{ID: "test", Platform: "web"},
		TypingFrequency: frequency,
	})
	result, err := runner.Run(context.Background(), []flow.Flow{{
		SourcePath: "flow.yaml",
		Steps:      steps,
	}})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	return result
}

func TestInputTextUsesExecutorTypingFrequencyWithoutDriverSupport(t *testing.T) {
	var typed []string
	var typedAt []time.Time
	driver := &mockDriver{executeFunc: func(step flow.Step) *core.CommandResult {
		input, ok := step.(*flow.InputTextStep)
		if !ok {
			return &core.CommandResult{Success: true}
		}
		typed = append(typed, input.Text)
		typedAt = append(typedAt, time.Now())
		return &core.CommandResult{Success: true}
	}}

	result := runTypingFlow(t, driver, 20, &flow.InputTextStep{
		BaseStep: flow.BaseStep{StepType: flow.StepInputText},
		Text:     "a👨‍👩‍👧‍👦é",
	})
	if result.Status != report.StatusPassed {
		t.Fatalf("status = %s, want passed", result.Status)
	}
	want := []string{"a", "👨‍👩‍👧‍👦", "é"}
	if len(typed) != len(want) {
		t.Fatalf("driver calls = %q, want %q", typed, want)
	}
	for i := range want {
		if typed[i] != want[i] {
			t.Fatalf("driver calls = %q, want %q", typed, want)
		}
		if i > 0 && typedAt[i].Sub(typedAt[i-1]) < 45*time.Millisecond {
			t.Fatalf("graphemes %q and %q were %v apart, want at least 45ms", typed[i-1], typed[i], typedAt[i].Sub(typedAt[i-1]))
		}
	}
}

func TestInputTextWithoutTypingFrequencyUsesOneDriverCall(t *testing.T) {
	var typed []string
	driver := &mockDriver{executeFunc: func(step flow.Step) *core.CommandResult {
		if input, ok := step.(*flow.InputTextStep); ok {
			typed = append(typed, input.Text)
		}
		return &core.CommandResult{Success: true}
	}}

	runTypingFlow(t, driver, 0, &flow.InputTextStep{
		BaseStep: flow.BaseStep{StepType: flow.StepInputText},
		Text:     "hello",
	})
	if len(typed) != 1 || typed[0] != "hello" {
		t.Fatalf("driver calls = %q, want [hello]", typed)
	}
}

func TestInputTextUsesDriverTypingWhenSupported(t *testing.T) {
	var typed []string
	driver := &typingMockDriver{mockDriver: &mockDriver{executeFunc: func(step flow.Step) *core.CommandResult {
		if input, ok := step.(*flow.InputTextStep); ok {
			typed = append(typed, input.Text)
		}
		return &core.CommandResult{Success: true}
	}}}

	runner := New(driver, RunnerConfig{
		OutputDir:       t.TempDir(),
		Artifacts:       ArtifactNever,
		Device:          report.Device{ID: "test", Platform: "ios"},
		TypingFrequency: 8,
	})
	_, err := runner.Run(context.Background(), []flow.Flow{{
		SourcePath: "flow.yaml",
		Steps: []flow.Step{&flow.InputTextStep{
			BaseStep: flow.BaseStep{StepType: flow.StepInputText},
			Text:     "hello",
		}},
	}})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if len(typed) != 1 || typed[0] != "hello" {
		t.Fatalf("driver calls = %q, want [hello]", typed)
	}
	if len(driver.frequencies) != 1 || driver.frequencies[0] != 8 {
		t.Fatalf("typing frequencies = %v, want [8]", driver.frequencies)
	}
}

func TestExternalSubFlowHonorsItsTypingFrequency(t *testing.T) {
	dir := t.TempDir()
	subFlow := filepath.Join(dir, "sub.yaml")
	body := "typingFrequency: 20\n---\n- inputText: ab\n"
	if err := os.WriteFile(subFlow, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	var typedAt []time.Time
	driver := &mockDriver{executeFunc: func(step flow.Step) *core.CommandResult {
		if _, ok := step.(*flow.InputTextStep); ok {
			typedAt = append(typedAt, time.Now())
		}
		return &core.CommandResult{Success: true}
	}}
	runner := New(driver, RunnerConfig{
		OutputDir:       t.TempDir(),
		Artifacts:       ArtifactNever,
		Device:          report.Device{ID: "test", Platform: "web"},
		TypingFrequency: 100,
	})
	_, err := runner.Run(context.Background(), []flow.Flow{{
		SourcePath: filepath.Join(dir, "main.yaml"),
		Steps: []flow.Step{&flow.RunFlowStep{
			BaseStep: flow.BaseStep{StepType: flow.StepRunFlow},
			File:     "sub.yaml",
		}},
	}})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if len(typedAt) != 2 {
		t.Fatalf("driver calls = %d, want 2", len(typedAt))
	}
	if gap := typedAt[1].Sub(typedAt[0]); gap < 45*time.Millisecond {
		t.Fatalf("sub-flow characters were %v apart, want at least 45ms", gap)
	}
}

func TestExternalSubFlowRestoresDriverTypingFrequency(t *testing.T) {
	dir := t.TempDir()
	subFlow := filepath.Join(dir, "sub.yaml")
	body := "typingFrequency: 20\n---\n- inputText: ab\n"
	if err := os.WriteFile(subFlow, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	driver := &typingMockDriver{mockDriver: &mockDriver{executeFunc: func(flow.Step) *core.CommandResult {
		return &core.CommandResult{Success: true}
	}}}
	runner := New(driver, RunnerConfig{
		OutputDir:       t.TempDir(),
		Artifacts:       ArtifactNever,
		Device:          report.Device{ID: "test", Platform: "ios"},
		TypingFrequency: 100,
	})
	_, err := runner.Run(context.Background(), []flow.Flow{{
		SourcePath: filepath.Join(dir, "main.yaml"),
		Steps: []flow.Step{&flow.RunFlowStep{
			BaseStep: flow.BaseStep{StepType: flow.StepRunFlow},
			File:     "sub.yaml",
		}},
	}})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	want := []int{100, 20, 100}
	if len(driver.frequencies) != len(want) {
		t.Fatalf("typing frequencies = %v, want %v", driver.frequencies, want)
	}
	for i := range want {
		if driver.frequencies[i] != want[i] {
			t.Fatalf("typing frequencies = %v, want %v", driver.frequencies, want)
		}
	}
}
