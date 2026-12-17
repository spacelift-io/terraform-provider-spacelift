package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs/search"
)

func NewRoleListResource() list.ListResource {
	return &sdkListResource[structs.Role]{
		typeName: "spacelift_role", singular: "role", plural: "roles",
		resource: resourceRole,
		attributes: func() map[string]listschema.Attribute {
			return map[string]listschema.Attribute{"name": listFilterAttributes("roles")["name"]}
		},
		fetchPage: func(ctx context.Context, client *internal.Client, _ search.SearchInput) ([]structs.Role, search.PageInfo, error) {
			var query struct {
				Roles []structs.Role `graphql:"roles"`
			}
			err := client.Query(ctx, "RoleList", &query, nil)
			return query.Roles, search.PageInfo{}, err
		},
		keep: func(filter *listFilter, role *structs.Role) bool {
			// System roles are built in, never managed by Terraform.
			return !role.IsSystem && filter.matches(role.Name, "", nil)
		},
		name:     func(role *structs.Role) string { return role.Name },
		populate: populateRole,
	}
}
