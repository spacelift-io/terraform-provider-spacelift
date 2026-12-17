package spacelift

import (
	"context"

	fwdiag "github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs/search"
)

func NewRepoListResource() list.ListResource {
	return &sdkListResource[structs.Repo]{
		typeName: "spacelift_repo", singular: "repo", plural: "repos",
		resource: resourceRepo,
		// The repo search names its label field labels.
		predicates: func(_ context.Context, _ tfsdk.Config, filter *listFilter) ([]search.SearchQueryPredicate, fwdiag.Diagnostics) {
			predicates := filter.predicates()
			for i := range predicates {
				if predicates[i].Field == "label" {
					predicates[i].Field = "labels"
				}
			}
			return predicates, nil
		},
		fetchPage: func(ctx context.Context, client *internal.Client, input search.SearchInput) ([]structs.Repo, search.PageInfo, error) {
			var query struct {
				Page searchPage[structs.Repo] `graphql:"searchRepos(input: $input)"`
			}
			err := client.Query(ctx, "RepoList", &query, map[string]any{"input": input})
			return query.Page.nodes(), query.Page.PageInfo, err
		},
		keep:     func(_ *listFilter, repo *structs.Repo) bool { return hasULID(repo.ULID) },
		name:     func(repo *structs.Repo) string { return repo.Name },
		populate: populateRepoResource,
	}
}
