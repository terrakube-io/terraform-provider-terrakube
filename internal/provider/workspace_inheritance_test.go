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
