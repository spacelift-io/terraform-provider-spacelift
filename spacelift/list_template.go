package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs/search"
)

func NewTemplateListResource() list.ListResource {
	return &sdkListResource[structs.Template]{
		typeName: "spacelift_template", singular: "template", plural: "templates",
		resource: resourceTemplate,
		fetchPage: func(ctx context.Context, client *internal.Client, input search.SearchInput) ([]structs.Template, search.PageInfo, error) {
			var query struct {
				Page searchPage[structs.Template] `graphql:"searchTemplates(input: $input)"`
			}
			err := client.Query(ctx, "TemplateList", &query, map[string]any{"input": input})
			return query.Page.nodes(), query.Page.PageInfo, err
		},
		keep:     func(_ *listFilter, template *structs.Template) bool { return hasULID(template.ULID) },
		name:     func(template *structs.Template) string { return template.Name },
		populate: populateTemplate,
	}
}
