package provider

import (
	"context"
	"regexp"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	terrakube "github.com/terrakube-io/terrakube-go"
)

const (
	workspaceGlobalRemoteStateDescription = "Whether every workspace in the organization may read this workspace's state " +
		"through the `terraform_remote_state` data source. Leave unset to preserve the server value " +
		"(true on creation). Set to false and list the readers in `shared_ids` to share the state with chosen workspaces only."
	workspaceSharedIDsDescription = "IDs of the workspaces that may read this workspace's state. Only used while " +
		"`global_remote_state` is false: when it is true, every workspace in the organization may read the state. " +
		"Leave unset to preserve the server value; set to an empty set to clear it."
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// addWorkspaceRemoteStateAttributes adds global_remote_state and shared_ids to a workspace
// resource schema. Both are Optional+Computed: an unset value is left out of the request, so the
// server keeps what it has.
func addWorkspaceRemoteStateAttributes(attributes map[string]schema.Attribute) {
	attributes["global_remote_state"] = schema.BoolAttribute{
		Optional:      true,
		Computed:      true,
		Description:   workspaceGlobalRemoteStateDescription,
		PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
	}
	attributes["shared_ids"] = schema.SetAttribute{
		ElementType:   types.StringType,
		Optional:      true,
		Computed:      true,
		Description:   workspaceSharedIDsDescription,
		PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
		Validators: []validator.Set{
			setvalidator.ValueStringsAre(stringvalidator.RegexMatches(uuidPattern, "must be a workspace ID (a UUID)")),
		},
	}
}

// setWorkspaceRemoteStateAttributes adds globalRemoteState and sharedIds to a create or update
// request. A value is sent when it is known and differs from prior; Create passes null priors.
func setWorkspaceRemoteStateAttributes(ctx context.Context, attributes patchAttributes, globalRemoteState, priorGlobalRemoteState types.Bool, sharedIDs, priorSharedIDs types.Set) diag.Diagnostics {
	if !globalRemoteState.IsUnknown() && !globalRemoteState.IsNull() && !globalRemoteState.Equal(priorGlobalRemoteState) {
		attributes["globalRemoteState"] = globalRemoteState.ValueBool()
	}

	if sharedIDs.IsUnknown() || sharedIDs.IsNull() || sharedIDs.Equal(priorSharedIDs) {
		return nil
	}
	var ids []string
	diags := sharedIDs.ElementsAs(ctx, &ids, false)
	if diags.HasError() {
		return diags
	}
	sort.Strings(ids)
	attributes["sharedIds"] = strings.Join(ids, ",")
	return diags
}

// workspaceRemoteStateValues returns global_remote_state and shared_ids as Terrakube sent them.
// Terrakube keeps shared_ids as one comma-separated string; a missing or empty string is an
// empty set, so a configured empty set reads back unchanged. A repeated ID is kept once, because
// a set cannot hold duplicates.
func workspaceRemoteStateValues(workspace *terrakube.Workspace) (types.Bool, types.Set) {
	elements := []attr.Value{}
	if workspace.SharedIDs != nil {
		seen := map[string]bool{}
		for _, id := range strings.Split(*workspace.SharedIDs, ",") {
			if id = strings.TrimSpace(id); id != "" && !seen[id] {
				seen[id] = true
				elements = append(elements, types.StringValue(id))
			}
		}
	}
	return types.BoolValue(workspace.GlobalRemoteState), types.SetValueMust(types.StringType, elements)
}
