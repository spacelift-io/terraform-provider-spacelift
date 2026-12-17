package spacelift

import (
	"context"
	"fmt"
	"slices"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/shurcooL/graphql"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/validations"
)

var deprecatedActions = []string{
	// "STACK_MANAGE", // Undeprecated
}

func resourceRole() *schema.Resource {
	return &schema.Resource{
		Description: "" +
			"`spacelift_role` represents a Spacelift **role** - " +
			"a collection of permissions that can be assigned to IdP groups or API keys " +
			"to control access to Spacelift resources and operations.\n\n" +
			"**Note:** you must have admin access to the `root` Space in order to create or mutate roles.",

		CreateContext: resourceRoleCreate,
		ReadContext:   resourceRoleRead,
		UpdateContext: resourceRoleUpdate,
		DeleteContext: resourceRoleDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughWithIdentity("id"),
		},

		Identity: &schema.ResourceIdentity{
			Version: 0,
			SchemaFunc: func() map[string]*schema.Schema {
				return map[string]*schema.Schema{
					"id": {Type: schema.TypeString, RequiredForImport: true},
				}
			},
		},

		Schema: map[string]*schema.Schema{
			"id": {
				Type:        schema.TypeString,
				Description: "Unique identifier (ULID) of the role. Example: `01K07523Q8B4TBF0YHQRF6J5MW`.",
				Computed:    true,
			},
			"slug": {
				Type:        schema.TypeString,
				Description: "URL-friendly unique identifier of the role, generated from the name. Example: `space-admin`.",
				Computed:    true,
			},
			"name": {
				Type:             schema.TypeString,
				Description:      "Human-readable, free-form name of the role",
				Required:         true,
				ValidateDiagFunc: validations.DisallowEmptyString,
			},
			"description": {
				Type:        schema.TypeString,
				Description: "Human-readable, free-form description of the role",
				Optional:    true,
			},
			"actions": {
				Type:        schema.TypeSet,
				Description: "List of actions (permissions) associated with the role. For example: `SPACE_READ`, `SPACE_WRITE`, `SPACE_ADMIN`, `RUN_TRIGGER`. All possible actions can be listed using the `spacelift_role_actions` data source.",
				Required:    true,
				MinItems:    1,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
		},
	}
}

func resourceRoleCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		CreateRole structs.Role `graphql:"roleCreate(input: $input)"`
	}

	actions, diagErr := actionsToGraphQLStringList(ctx, meta.(*internal.Client), d.Get("actions").(*schema.Set))
	if diagErr.HasError() {
		return diagErr
	}

	input := structs.RoleInput{
		Name:    toString(d.Get("name")),
		Actions: actions,
	}

	if description, ok := d.GetOk("description"); ok {
		input.Description = toOptionalString(description)
	}

	variables := map[string]any{"input": input}

	if err := meta.(*internal.Client).Mutate(ctx, "RoleCreate", &mutation, variables); err != nil {
		return diag.Errorf("could not create role: %v", internal.FromSpaceliftError(err))
	}

	d.SetId(mutation.CreateRole.ID)

	return resourceRoleRead(ctx, d, meta)
}

func resourceRoleRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var query struct {
		Role *structs.Role `graphql:"role(id: $id)"`
	}

	variables := map[string]any{"id": graphql.ID(d.Id())}
	if err := meta.(*internal.Client).Query(ctx, "RoleRead", &query, variables); err != nil {
		return diag.Errorf("could not query for role: %v", err)
	}

	role := query.Role
	if role == nil {
		return removeFromState(d, "role")
	}

	return populateRole(d, role)
}

func populateRole(d *schema.ResourceData, role *structs.Role) diag.Diagnostics {
	d.SetId(role.ID)
	if err := internal.SetIdentity(d, "id", role.ID); err != nil {
		return diag.FromErr(err)
	}

	d.Set("name", role.Name)
	d.Set("slug", role.Slug)
	d.Set("description", role.Description)

	var diags diag.Diagnostics
	actions := schema.NewSet(schema.HashString, []any{})
	for _, action := range role.Actions {
		actions.Add(string(action))
		if slices.Contains(deprecatedActions, string(action)) {
			diags = append(diags, diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  fmt.Sprintf("Action %q is deprecated", string(action)),
			})
		}
	}
	d.Set("actions", actions)

	return diags
}

func resourceRoleUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		UpdateRole structs.Role `graphql:"roleUpdate(id: $id, input: $input)"`
	}

	input := structs.RoleUpdateInput{}
	if d.HasChange("name") {
		input.Name = toOptionalString(d.Get("name"))
	}

	if d.HasChange("description") {
		input.Description = toOptionalString(d.Get("description"))
	}

	if d.HasChange("actions") {
		actions, diag := actionsToGraphQLStringList(ctx, meta.(*internal.Client), d.Get("actions").(*schema.Set))
		if diag.HasError() {
			return diag
		}

		input.Actions = &actions
	}

	variables := map[string]any{
		"id":    toID(d.Id()),
		"input": input,
	}

	if err := meta.(*internal.Client).Mutate(ctx, "RoleUpdate", &mutation, variables); err != nil {
		return diag.Errorf("could not update role: %v", internal.FromSpaceliftError(err))
	}

	return resourceRoleRead(ctx, d, meta)
}

func resourceRoleDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		DeleteRole *structs.Role `graphql:"roleDelete(id: $id)"`
	}

	variables := map[string]any{"id": toID(d.Id())}

	if err := meta.(*internal.Client).Mutate(ctx, "RoleDelete", &mutation, variables); err != nil {
		return diag.Errorf("could not delete role: %v", internal.FromSpaceliftError(err))
	}

	d.SetId("")

	return nil
}

func actionsToGraphQLStringList(ctx context.Context, client *internal.Client, actionSet *schema.Set) ([]graphql.String, diag.Diagnostics) {
	ret := []graphql.String{}

	for _, action := range actionSet.List() {
		ret = append(ret, graphql.String(action.(string)))
	}

	return validateActions(ctx, client, ret)
}

func validateActions(ctx context.Context, client *internal.Client, actions []graphql.String) ([]graphql.String, diag.Diagnostics) {
	if len(actions) == 0 {
		return nil, diag.Errorf("actions must not be empty")
	}

	introspectionClient := internal.NewIntrospectionClient(client)

	enumValues, err := introspectionClient.GetEnumValues(ctx, "Action", internal.WithIncludeDeprecated(true))
	if err != nil {
		return nil, diag.Errorf("could not fetch action enum values: %v", err)
	}

	for _, action := range actions {
		if !slices.Contains(enumValues, string(action)) {
			return nil, diag.Errorf("action %s is not a valid action. valid actions are: %v", action, enumValues)
		}
	}

	return actions, nil
}
