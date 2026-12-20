package provider

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// environmentVariableName matches a POSIX environment variable name.
var environmentVariableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// compactJWT matches a compact JWS, three base64url segments, which an OIDC ID token is. Checking
// for one catches a name that points at the wrong variable, such as one holding a cloud secret,
// before the provider sends it to the endpoint.
var compactJWT = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$`)

// environmentVariableNameValidator checks that identity_token_environment_variable_name is a
// variable name. Its diagnostic never repeats the value, as a token pasted in place of the name
// is a secret.
type environmentVariableNameValidator struct{}

func (environmentVariableNameValidator) Description(context.Context) string {
	return "value must be an environment variable name: letters, digits and underscores, not starting with a digit"
}

func (v environmentVariableNameValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (environmentVariableNameValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	// Unknown values are validated again once they are known.
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if !environmentVariableName.MatchString(req.ConfigValue.ValueString()) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid identity token environment variable name",
			"identity_token_environment_variable_name must be the name of the environment variable that holds the "+
				"token, made of letters, digits and underscores and not starting with a digit, not the token itself. "+
				"The value is not shown in case it is a secret.")
	}
}
