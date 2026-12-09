package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs/search"
)

func NewBlueprintListResource() list.ListResource {
	return &sdkListResource[structs.Blueprint]{
		typeName: "spacelift_blueprint", singular: "blueprint", plural: "blueprints",
		resource: resourceBlueprint,
		fetchPage: func(ctx context.Context, client *internal.Client, input search.SearchInput) ([]structs.Blueprint, search.PageInfo, error) {
			var query struct {
				Page searchPage[structs.Blueprint] `graphql:"searchBlueprints(input: $input)"`
			}
			err := client.Query(ctx, "BlueprintList", &query, map[string]any{"input": input})
			return query.Page.nodes(), query.Page.PageInfo, err
		},
		keep:     func(_ *listFilter, blueprint *structs.Blueprint) bool { return hasULID(blueprint.ULID) },
		name:     func(blueprint *structs.Blueprint) string { return blueprint.Name },
		populate: populateBlueprint,
	}
}
