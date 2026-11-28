package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// resourceIdentity lists the attributes that identify a resource, in the order of its import ID.
// Each is a string attribute of the resource with the same name, so the identity is copied from
// the state, and an import block with an identity sets the same attributes the import ID does.
//
// An identity must not change for an existing resource, so every attribute in it is either the
// computed id or forces a replacement when it changes (TestResourceIdentityIsStable).
type resourceIdentity []string

// schema builds the identity schema. Every attribute is needed to import the resource.
func (i resourceIdentity) schema(resp *resource.IdentitySchemaResponse) {
	attributes := make(map[string]identityschema.Attribute, len(i))
	for _, name := range i {
		attributes[name] = identityschema.StringAttribute{
			RequiredForImport: true,
			Description:       identityAttributeDescription(name),
		}
	}
	resp.IdentitySchema = identityschema.Schema{Attributes: attributes}
}

func identityAttributeDescription(name string) string {
	if name == "id" {
		return "ID of the resource."
	}
	return "ID of the " + strings.ReplaceAll(strings.TrimSuffix(name, "_id"), "_", " ") + " the resource belongs to."
}

// set copies the identity attributes from state into identity. identity is nil when the
// framework does not track an identity for the request.
func (i resourceIdentity) set(ctx context.Context, state tfsdk.State, identity *tfsdk.ResourceIdentity) diag.Diagnostics {
	var diags diag.Diagnostics
	if identity == nil {
		return diags
	}
	for _, name := range i {
		var value types.String
		diags.Append(state.GetAttribute(ctx, path.Root(name), &value)...)
		diags.Append(identity.SetAttribute(ctx, path.Root(name), value)...)
	}
	return diags
}

// importFromIdentity handles an import block that gives an identity instead of an import ID
// (Terraform 1.12 and later): it copies the identity attributes into the state. It returns false
// for an import ID, which the resource parses itself.
func (i resourceIdentity) importFromIdentity(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) bool {
	if req.ID != "" || req.Identity == nil {
		return false
	}
	for _, name := range i {
		var value types.String
		resp.Diagnostics.Append(req.Identity.GetAttribute(ctx, path.Root(name), &value)...)
		if resp.Diagnostics.HasError() {
			return true
		}
		if value.ValueString() == "" {
			resp.Diagnostics.AddAttributeError(path.Root(name), "Missing import identity attribute",
				"The import block's identity must set "+name+".")
			return true
		}
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(name), value)...)
	}
	return true
}
