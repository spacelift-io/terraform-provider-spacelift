package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs/search"
)

func NewSavedFilterListResource() list.ListResource {
	return &sdkListResource[structs.SavedFilter]{
		typeName: "spacelift_saved_filter", singular: "saved filter", plural: "saved filters",
		resource: resourceSavedFilter,
		attributes: func() map[string]listschema.Attribute {
			return map[string]listschema.Attribute{"name": listFilterAttributes("saved filters")["name"]}
		},
		fetchPage: func(ctx context.Context, client *internal.Client, _ search.SearchInput) ([]structs.SavedFilter, search.PageInfo, error) {
			var query struct {
				SavedFilters []structs.SavedFilter `graphql:"savedFilters"`
			}
			err := client.Query(ctx, "SavedFilterList", &query, nil)
			return query.SavedFilters, search.PageInfo{}, err
		},
		keep: func(filter *listFilter, savedFilter *structs.SavedFilter) bool {
			return filter.matches(savedFilter.Name, "", nil)
		},
		name:     func(savedFilter *structs.SavedFilter) string { return savedFilter.Name },
		populate: populateSavedFilter,
	}
}
