package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"testing"
)

func TestDefaultAgentIsolation(t *testing.T) {
	m := defaultModel{Agent: types.StringValue("a"), Project: types.StringValue("p")}
	r := defaultAssignment{agent: true}
	if p := r.patch(m, false); *p.Relationships["defaultAgent"].ID != "a" || p.Attributes != nil {
		t.Fatal(p)
	}
	if p := r.patch(m, true); p.Relationships["defaultAgent"].ID != nil || p.Attributes != nil {
		t.Fatal(p)
	}
}
