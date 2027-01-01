package spacelift

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/validations"
)

const (
	apiKeyRoleAttachmentPrefix          = "API"
	flowsProjectRoleAttachmentPrefix    = "FLOWS"
	idpGroupMappingRoleAttachmentPrefix = "IDP"
	stackRoleAttachmentPrefix           = "STACK"
	userRoleAttachmentPrefix            = "USER"
)

func resourceRoleAttachment() *schema.Resource {
	return &schema.Resource{
		Description: "" +
			"`spacelift_role_attachment` represents a Spacelift role attachment " +
			"between an API key and a role within a specific space, " +
			"a Flows project and a role within a specific space, " +
			"an IdP Group Mapping and a role within a specific space, " +
			"a stack and a role within a specific space, " +
			"or a user and a role within a specific space. " +
			"Exactly one of `api_key_id`, `flows_project_id`, `idp_group_mapping_id`, `stack_id`, or `user_id` must be set.",

		CreateContext: resourceRoleAttachmentCreate,
		ReadContext:   resourceRoleAttachmentRead,
		DeleteContext: resourceRoleAttachmentDelete,

		Importer: &schema.ResourceImporter{
			StateContext: resourceRoleAttachmentImport,
		},

		Schema: map[string]*schema.Schema{
			"api_key_id": {
				Type:         schema.TypeString,
				Description:  "ID of the API key (ULID format) to attach to the role. For example: `01F8Z5K4Y3D1G2H3J4K5L6M7N8`.",
				Optional:     true,
				ForceNew:     true,
				ExactlyOneOf: []string{"api_key_id", "flows_project_id", "idp_group_mapping_id", "stack_id", "user_id"},
			},
			"flows_project_id": {
				Type:         schema.TypeString,
				Description:  "ID of the Flows project (UUID format) to attach to the role. For example: `0f8fad5b-d9cb-469f-a165-70867728950e`.",
				Optional:     true,
				ForceNew:     true,
				ExactlyOneOf: []string{"api_key_id", "flows_project_id", "idp_group_mapping_id", "stack_id", "user_id"},
			},
			"idp_group_mapping_id": {
				Type:         schema.TypeString,
				Description:  "ID of the IdP Group Mapping (ULID format) to attach to the role. For example: `01F8Z5K4Y3D1G2H3J4K5L6M7N8`.",
				Optional:     true,
				ForceNew:     true,
				ExactlyOneOf: []string{"api_key_id", "flows_project_id", "idp_group_mapping_id", "stack_id", "user_id"},
			},
			"stack_id": {
				Type:         schema.TypeString,
				Description:  "Slug of the Stack to attach to the role. For example: `my-stack`.",
				Optional:     true,
				ForceNew:     true,
				ExactlyOneOf: []string{"api_key_id", "flows_project_id", "idp_group_mapping_id", "stack_id", "user_id"},
			},
			"user_id": {
				Type:         schema.TypeString,
				Description:  "ID of the user (ULID format) to attach to the role. For example: `01F8Z5K4Y3D1G2H3J4K5L6M7N8`.",
				Optional:     true,
				ForceNew:     true,
				ExactlyOneOf: []string{"api_key_id", "flows_project_id", "idp_group_mapping_id", "stack_id", "user_id"},
			},
			"role_id": {
				Type:             schema.TypeString,
				Description:      "ID of the role (ULID format) to attach to the API key, Flows project, IdP Group, stack, or user. For example: `01F8Z5K4Y3D1G2H3J4K5L6M7N8`.",
				Required:         true,
				ForceNew:         true,
				ValidateDiagFunc: validations.DisallowEmptyString,
			},
			"space_id": {
				Type:             schema.TypeString,
				Description:      "ID of the space where the role attachment should be created",
				Required:         true,
				ForceNew:         true,
				ValidateDiagFunc: validations.DisallowEmptyString,
			},
		},
	}
}

func resourceRoleAttachmentImport(_ context.Context, d *schema.ResourceData, _ any) ([]*schema.ResourceData, error) {
	id := d.Id()
	parts := strings.Split(id, "/")
	if len(parts) != 2 || parts[1] == "" {
		return nil, fmt.Errorf(
			"invalid import ID %q: expected <PREFIX>/<ROLE_ATTACHMENT_ID> where <PREFIX> is one of the literal prefixes %s, %s, %s, %s, or %s",
			id,
			apiKeyRoleAttachmentPrefix,
			flowsProjectRoleAttachmentPrefix,
			idpGroupMappingRoleAttachmentPrefix,
			stackRoleAttachmentPrefix,
			userRoleAttachmentPrefix,
		)
	}

	switch prefix := parts[0]; prefix {
	case apiKeyRoleAttachmentPrefix,
		flowsProjectRoleAttachmentPrefix,
		idpGroupMappingRoleAttachmentPrefix,
		stackRoleAttachmentPrefix,
		userRoleAttachmentPrefix:
		return []*schema.ResourceData{d}, nil
	default:
		return nil, fmt.Errorf(
			"invalid import ID prefix %q in %q: prefix must be one of the literal values %s, %s, %s, %s, or %s",
			prefix,
			id,
			apiKeyRoleAttachmentPrefix,
			flowsProjectRoleAttachmentPrefix,
			idpGroupMappingRoleAttachmentPrefix,
			stackRoleAttachmentPrefix,
			userRoleAttachmentPrefix,
		)
	}
}

func resourceRoleAttachmentCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	apiKeyID := d.Get("api_key_id").(string)
	flowsProjectID := d.Get("flows_project_id").(string)
	stackID := d.Get("stack_id").(string)
	userID := d.Get("user_id").(string)

	if apiKeyID != "" {
		return createAPIKeyRoleBinding(ctx, d, meta)
	}

	if flowsProjectID != "" {
		return createFlowsProjectRoleBinding(ctx, d, meta)
	}

	if stackID != "" {
		return createStackRoleBinding(ctx, d, meta)
	}

	if userID != "" {
		return createUserRoleBinding(ctx, d, meta)
	}

	return createIDPGroupMappingRoleBinding(ctx, d, meta)
}

func createAPIKeyRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		CreateRoleBinding structs.APIKeyRoleBinding `graphql:"apiKeyRoleBindingCreate(input: $input)"`
	}

	variables := map[string]any{
		"input": structs.ApiKeyRoleBindingInput{
			APIKeyID: toID(d.Get("api_key_id").(string)),
			RoleID:   toID(d.Get("role_id").(string)),
			SpaceID:  toID(d.Get("space_id").(string)),
		},
	}

	if err := meta.(*internal.Client).Mutate(ctx, "ApiKeyRoleBindingCreate", &mutation, variables); err != nil {
		return diag.Errorf("could not create role attachment: %v", internal.FromSpaceliftError(err))
	}

	d.SetId(fmt.Sprintf("%s/%s", apiKeyRoleAttachmentPrefix, mutation.CreateRoleBinding.ID))

	return resourceRoleAttachmentRead(ctx, d, meta)
}

func createUserRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		CreateRoleBindings []structs.UserRoleBinding `graphql:"userRoleBindingBatchCreate(input: $input)"`
	}

	variables := map[string]any{
		"input": structs.UserRoleBindingBatchInput{
			Bindings: []structs.UserRoleBindingInput{
				{
					UserID:  toID(d.Get("user_id").(string)),
					RoleID:  toID(d.Get("role_id").(string)),
					SpaceID: toID(d.Get("space_id").(string)),
				},
			},
		},
	}

	if err := meta.(*internal.Client).Mutate(ctx, "UserRoleBindingBatchCreate", &mutation, variables); err != nil {
		return diag.Errorf("could not create user role binding: %v", internal.FromSpaceliftError(err))
	}

	if len(mutation.CreateRoleBindings) == 0 {
		return diag.Errorf("no user role binding was created")
	}

	d.SetId(fmt.Sprintf("%s/%s", userRoleAttachmentPrefix, mutation.CreateRoleBindings[0].ID))

	return resourceRoleAttachmentRead(ctx, d, meta)
}

func createFlowsProjectRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		CreateRoleBindings []structs.FlowsProjectRoleBinding `graphql:"flowsProjectRoleBindingBatchCreate(input: $input)"`
	}

	variables := map[string]any{
		"input": structs.FlowsProjectRoleBindingBatchInput{
			Bindings: []structs.FlowsProjectRoleBindingInput{
				{
					FlowsProjectID: toID(d.Get("flows_project_id").(string)),
					RoleID:         toID(d.Get("role_id").(string)),
					SpaceID:        toID(d.Get("space_id").(string)),
				},
			},
		},
	}

	if err := meta.(*internal.Client).Mutate(ctx, "FlowsProjectRoleBindingBatchCreate", &mutation, variables); err != nil {
		return diag.Errorf("could not create Flows project role binding: %v", internal.FromSpaceliftError(err))
	}

	if len(mutation.CreateRoleBindings) == 0 {
		return diag.Errorf("no Flows project role binding was created")
	}

	d.SetId(fmt.Sprintf("%s/%s", flowsProjectRoleAttachmentPrefix, mutation.CreateRoleBindings[0].ID))

	return resourceRoleAttachmentRead(ctx, d, meta)
}

func createIDPGroupMappingRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		CreateRoleBinding structs.UserGroupRoleBinding `graphql:"userGroupRoleBindingCreate(input: $input)"`
	}

	variables := map[string]any{
		"input": structs.UserGroupRoleBindingInput{
			UserGroupID: toID(d.Get("idp_group_mapping_id").(string)),
			RoleID:      toID(d.Get("role_id").(string)),
			SpaceID:     toID(d.Get("space_id").(string)),
		},
	}

	if err := meta.(*internal.Client).Mutate(ctx, "UserGroupRoleBindingCreate", &mutation, variables); err != nil {
		return diag.Errorf("could not create user group role binding: %v", internal.FromSpaceliftError(err))
	}

	d.SetId(fmt.Sprintf("%s/%s", idpGroupMappingRoleAttachmentPrefix, mutation.CreateRoleBinding.ID))

	return resourceRoleAttachmentRead(ctx, d, meta)
}

func createStackRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		CreateRoleBinding structs.StackRoleBinding `graphql:"stackRoleBindingCreate(input: $input)"`
	}

	variables := map[string]any{
		"input": structs.StackRoleBindingInput{
			StackID: toID(d.Get("stack_id").(string)),
			RoleID:  toID(d.Get("role_id").(string)),
			SpaceID: toID(d.Get("space_id").(string)),
		},
	}

	if err := meta.(*internal.Client).Mutate(ctx, "StackRoleBindingCreate", &mutation, variables); err != nil {
		return diag.Errorf("could not create stack role binding: %v", internal.FromSpaceliftError(err))
	}

	d.SetId(fmt.Sprintf("%s/%s", stackRoleAttachmentPrefix, mutation.CreateRoleBinding.ID))

	return resourceRoleAttachmentRead(ctx, d, meta)
}

func resourceRoleAttachmentRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	id := d.Id()

	if strings.HasPrefix(id, apiKeyRoleAttachmentPrefix) {
		return readAPIKeyRoleBinding(ctx, d, meta)
	}

	if strings.HasPrefix(id, flowsProjectRoleAttachmentPrefix) {
		return readFlowsProjectRoleBinding(ctx, d, meta)
	}

	if strings.HasPrefix(id, stackRoleAttachmentPrefix) {
		return readStackRoleBinding(ctx, d, meta)
	}

	if strings.HasPrefix(id, userRoleAttachmentPrefix) {
		return readUserRoleBinding(ctx, d, meta)
	}

	return readIDPGroupMappingRoleBinding(ctx, d, meta)
}

func readAPIKeyRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var query struct {
		APIKeyRoleBinding *structs.APIKeyRoleBinding `graphql:"apiKeyRoleBinding(id: $id)"`
	}

	id := strings.TrimPrefix(d.Id(), apiKeyRoleAttachmentPrefix+"/")
	variables := map[string]any{
		"id": toID(id),
	}

	if err := meta.(*internal.Client).Query(ctx, "ApiKeyRoleBindingRead", &query, variables); err != nil {
		return diag.Errorf("could not query for role attachment: %v", internal.FromSpaceliftError(err))
	}

	if query.APIKeyRoleBinding == nil {
		return removeFromState(d, "role attachment")
	}

	roleBinding := query.APIKeyRoleBinding

	d.Set("api_key_id", roleBinding.APIKeyID)
	d.Set("role_id", roleBinding.Role.ID)
	d.Set("space_id", roleBinding.Space.ID)

	return nil
}

func readUserRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var query struct {
		UserRoleBinding *structs.UserRoleBinding `graphql:"userRoleBinding(id: $id)"`
	}

	id := strings.TrimPrefix(d.Id(), userRoleAttachmentPrefix+"/")
	variables := map[string]any{
		"id": toID(id),
	}

	if err := meta.(*internal.Client).Query(ctx, "UserRoleBindingRead", &query, variables); err != nil {
		return diag.Errorf("could not query for user role binding: %v", internal.FromSpaceliftError(err))
	}

	if query.UserRoleBinding == nil {
		return removeFromState(d, "role attachment")
	}

	roleBinding := query.UserRoleBinding

	d.Set("user_id", roleBinding.UserID)
	d.Set("role_id", roleBinding.RoleID)
	d.Set("space_id", roleBinding.Space.ID)

	return nil
}

func readFlowsProjectRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var query struct {
		FlowsProjectRoleBinding *structs.FlowsProjectRoleBinding `graphql:"flowsProjectRoleBinding(id: $id)"`
	}

	id := strings.TrimPrefix(d.Id(), flowsProjectRoleAttachmentPrefix+"/")
	variables := map[string]any{
		"id": toID(id),
	}

	if err := meta.(*internal.Client).Query(ctx, "FlowsProjectRoleBindingRead", &query, variables); err != nil {
		return diag.Errorf("could not query for Flows project role binding: %v", internal.FromSpaceliftError(err))
	}

	if query.FlowsProjectRoleBinding == nil {
		return removeFromState(d, "role attachment")
	}

	roleBinding := query.FlowsProjectRoleBinding

	if err := d.Set("flows_project_id", roleBinding.FlowsProjectID); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("role_id", roleBinding.Role.ID); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("space_id", roleBinding.Space.ID); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func readIDPGroupMappingRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var query struct {
		UserGroupRoleBinding *structs.UserGroupRoleBinding `graphql:"userGroupRoleBinding(id: $id)"`
	}

	id := strings.TrimPrefix(d.Id(), idpGroupMappingRoleAttachmentPrefix+"/")
	variables := map[string]any{
		"id": toID(id),
	}

	if err := meta.(*internal.Client).Query(ctx, "UserGroupRoleBindingRead", &query, variables); err != nil {
		return diag.Errorf("could not query for user group role binding: %v", internal.FromSpaceliftError(err))
	}

	if query.UserGroupRoleBinding == nil {
		return removeFromState(d, "role attachment")
	}

	roleBinding := query.UserGroupRoleBinding

	d.Set("idp_group_mapping_id", roleBinding.UserGroup.ID)
	d.Set("role_id", roleBinding.RoleID)
	d.Set("space_id", roleBinding.Space.ID)

	return nil
}

func readStackRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var query struct {
		StackRoleBinding *structs.StackRoleBinding `graphql:"stackRoleBinding(id: $id)"`
	}

	id := strings.TrimPrefix(d.Id(), stackRoleAttachmentPrefix+"/")
	variables := map[string]any{
		"id": toID(id),
	}

	if err := meta.(*internal.Client).Query(ctx, "StackRoleBindingRead", &query, variables); err != nil {
		return diag.Errorf("could not query for stack role binding: %v", internal.FromSpaceliftError(err))
	}

	if query.StackRoleBinding == nil {
		return removeFromState(d, "role attachment")
	}

	roleBinding := query.StackRoleBinding

	if err := d.Set("stack_id", roleBinding.StackID); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("role_id", roleBinding.Role.ID); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("space_id", roleBinding.Space.ID); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceRoleAttachmentDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	id := d.Id()

	if strings.HasPrefix(id, apiKeyRoleAttachmentPrefix) {
		return deleteAPIKeyRoleBinding(ctx, d, meta)
	}

	if strings.HasPrefix(id, flowsProjectRoleAttachmentPrefix) {
		return deleteFlowsProjectRoleBinding(ctx, d, meta)
	}

	if strings.HasPrefix(id, stackRoleAttachmentPrefix) {
		return deleteStackRoleBinding(ctx, d, meta)
	}

	if strings.HasPrefix(id, userRoleAttachmentPrefix) {
		return deleteUserRoleBinding(ctx, d, meta)
	}

	return deleteIDPGroupMappingRoleBinding(ctx, d, meta)
}

func deleteAPIKeyRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		DeleteRoleBinding *structs.APIKeyRoleBinding `graphql:"apiKeyRoleBindingDelete(id: $id)"`
	}

	id := strings.TrimPrefix(d.Id(), apiKeyRoleAttachmentPrefix+"/")
	variables := map[string]any{
		"id": toID(id),
	}

	err := meta.(*internal.Client).Mutate(ctx, "ApiKeyRoleBindingDelete", &mutation, variables)
	return handleRoleBindingDeleteError(err, d, "could not delete role attachment")
}

func deleteUserRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		DeleteRoleBinding *structs.UserRoleBinding `graphql:"userRoleBindingDelete(id: $id)"`
	}

	id := strings.TrimPrefix(d.Id(), userRoleAttachmentPrefix+"/")
	variables := map[string]any{
		"id": toID(id),
	}

	err := meta.(*internal.Client).Mutate(ctx, "UserRoleBindingDelete", &mutation, variables)
	return handleRoleBindingDeleteError(err, d, "could not delete user role binding")
}

func deleteFlowsProjectRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		DeleteRoleBinding *structs.FlowsProjectRoleBinding `graphql:"flowsProjectRoleBindingDelete(id: $id)"`
	}

	id := strings.TrimPrefix(d.Id(), flowsProjectRoleAttachmentPrefix+"/")
	variables := map[string]any{
		"id": toID(id),
	}

	err := meta.(*internal.Client).Mutate(ctx, "FlowsProjectRoleBindingDelete", &mutation, variables)
	return handleRoleBindingDeleteError(err, d, "could not delete Flows project role binding")
}

func deleteIDPGroupMappingRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		DeleteRoleBinding *structs.UserGroupRoleBinding `graphql:"userGroupRoleBindingDelete(id: $id)"`
	}

	id := strings.TrimPrefix(d.Id(), idpGroupMappingRoleAttachmentPrefix+"/")
	variables := map[string]any{
		"id": toID(id),
	}

	err := meta.(*internal.Client).Mutate(ctx, "UserGroupRoleBindingDelete", &mutation, variables)
	return handleRoleBindingDeleteError(err, d, "could not delete user group role binding")
}

func deleteStackRoleBinding(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		DeleteRoleBinding *structs.StackRoleBinding `graphql:"stackRoleBindingDelete(id: $id)"`
	}

	id := strings.TrimPrefix(d.Id(), stackRoleAttachmentPrefix+"/")
	variables := map[string]any{
		"id": toID(id),
	}

	err := meta.(*internal.Client).Mutate(ctx, "StackRoleBindingDelete", &mutation, variables)
	return handleRoleBindingDeleteError(err, d, "could not delete stack role binding")
}

func handleRoleBindingDeleteError(err error, d *schema.ResourceData, errorMessage string) diag.Diagnostics {
	if err == nil {
		d.SetId("")
		return nil
	}

	// Already deleted
	if strings.Contains(err.Error(), "not found") {
		d.SetId("")
		return nil
	}

	return diag.Errorf("%s: %v", errorMessage, internal.FromSpaceliftError(err))
}
