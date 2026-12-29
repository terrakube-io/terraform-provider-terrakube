package provider

import (
	tk "github.com/terrakube-io/terrakube-go"
	"testing"
)

func TestWorkspaceInheritance(t *testing.T) {
	var m WorkspaceCliResourceModel
	setWorkspaceCliState(&m, &tk.Workspace{InheritAgent: new(true), EffectiveAgentID: new("agent"), ProjectRemoteState: new(false)})
	if !m.InheritAgent.ValueBool() || m.EffectiveAgentID.ValueString() != "agent" || !m.AgentId.IsNull() || m.ProjectRemoteState.IsNull() {
		t.Fatal("effective settings must stay separate from local overrides")
	}
	setWorkspaceCliState(&m, &tk.Workspace{})
	if !m.InheritAgent.IsNull() || !m.EffectiveAgentID.IsNull() {
		t.Fatal("legacy workspace should have no inherited settings")
	}
}

func TestWorkspaceDriftMetrics(t *testing.T) {
	var m WorkspaceCliResourceModel
	setWorkspaceCliState(&m, &tk.Workspace{DriftDetectionEnabled: new(false), DriftAdd: new(0), CurrentMonthlyCost: new(1.25)})
	if m.DriftDetectionEnabled.IsNull() || m.DriftAdd.IsNull() || !m.DriftDestroy.IsNull() || m.CurrentMonthlyCost.ValueFloat64() != 1.25 {
		t.Fatal("zero, missing and decimal metrics must be preserved")
	}
}
