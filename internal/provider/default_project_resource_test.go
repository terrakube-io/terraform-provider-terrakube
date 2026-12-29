package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"testing"
)

func TestDefaultIsolation(t *testing.T) {
	m := defaultModel{Agent: types.StringValue("a"), Project: types.StringValue("p")}
	r := defaultAssignment{}
	if p := r.patch(m, false); p.Attributes["default_project_id"] != "p" || p.Relationships != nil {
		t.Fatal(p)
	}
	if p := r.patch(m, true); p.Attributes["default_project_id"] != nil {
		t.Fatal(p)
	}
}
