package spacelift

import (
	"context"

	fwdiag "github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/shurcooL/graphql"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs/search"
)

func vcsIntegrationPredicates(provider string) func(context.Context, tfsdk.Config, *listFilter) ([]search.SearchQueryPredicate, fwdiag.Diagnostics) {
	return func(_ context.Context, _ tfsdk.Config, filter *listFilter) ([]search.SearchQueryPredicate, fwdiag.Diagnostics) {
		return append(filter.predicates(), search.SearchQueryPredicate{
			Field:      "provider",
			Constraint: search.SearchQueryFieldConstraint{EnumEquals: &[]graphql.String{graphql.String(provider)}},
		}), nil
	}
}

// vcsIntegrationFetchPage searches the integrations of every provider type. A
// result has no ULID and none of its provider's own fields, so read fetches
// each one again with the query of its type.
func vcsIntegrationFetchPage[T any](read func(ctx context.Context, client *internal.Client, id string) (*T, error)) func(context.Context, *internal.Client, search.SearchInput) ([]T, search.PageInfo, error) {
	return func(ctx context.Context, client *internal.Client, input search.SearchInput) ([]T, search.PageInfo, error) {
		var query struct {
			Page searchPage[struct {
				ID string `graphql:"id"`
			}] `graphql:"searchVCSIntegrations(input: $input)"`
		}
		if err := client.Query(ctx, "VCSIntegrationList", &query, map[string]any{"input": input}); err != nil {
			return nil, search.PageInfo{}, err
		}

		var integrations []T
		for _, node := range query.Page.nodes() {
			integration, err := read(ctx, client, node.ID)
			if err != nil {
				return nil, search.PageInfo{}, err
			}
			// The search returns default integrations even when the session can't
			// read the root space they are in.
			if integration != nil {
				integrations = append(integrations, *integration)
			}
		}

		return integrations, query.Page.PageInfo, nil
	}
}
