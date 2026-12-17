package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs/search"
)

func NewPluginTemplateListResource() list.ListResource {
	return &sdkListResource[structs.PluginTemplate]{
		typeName: "spacelift_plugin_template", singular: "plugin template", plural: "plugin templates",
		resource: resourcePluginTemplate,
		attributes: func() map[string]listschema.Attribute {
			attributes := listFilterAttributes("plugin templates")
			return map[string]listschema.Attribute{"name": attributes["name"], "labels": attributes["labels"]}
		},
		fetchPage: func(ctx context.Context, client *internal.Client, _ search.SearchInput) ([]structs.PluginTemplate, search.PageInfo, error) {
			var query struct {
				PluginTemplates []structs.PluginTemplate `graphql:"pluginTemplates"`
			}
			err := client.Query(ctx, "PluginTemplateList", &query, nil)
			return query.PluginTemplates, search.PageInfo{}, err
		},
		keep: func(filter *listFilter, template *structs.PluginTemplate) bool {
			// Global templates are shared with every account and belong to none.
			if template.IsGlobal || !hasULID(template.ULID) {
				return false
			}
			return filter.matches(template.Name, "", template.Labels)
		},
		name:     func(template *structs.PluginTemplate) string { return template.Name },
		populate: populatePluginTemplate,
	}
}
