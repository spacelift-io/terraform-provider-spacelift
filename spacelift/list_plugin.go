package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs/search"
)

func NewPluginListResource() list.ListResource {
	return &sdkListResource[structs.Plugin]{
		typeName: "spacelift_plugin", singular: "plugin", plural: "plugins",
		resource: resourcePlugin,
		fetchPage: func(ctx context.Context, client *internal.Client, _ search.SearchInput) ([]structs.Plugin, search.PageInfo, error) {
			var query struct {
				Plugins []structs.Plugin `graphql:"plugins"`
			}
			err := client.Query(ctx, "PluginList", &query, nil)
			return query.Plugins, search.PageInfo{}, err
		},
		keep: func(filter *listFilter, plugin *structs.Plugin) bool {
			return hasULID(plugin.ULID) && filter.matches(plugin.Name, plugin.SpaceDetails.ID, plugin.Labels)
		},
		name:     func(plugin *structs.Plugin) string { return plugin.Name },
		populate: populatePlugin,
	}
}
