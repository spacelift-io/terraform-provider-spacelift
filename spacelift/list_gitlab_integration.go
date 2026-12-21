package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

func NewGitLabIntegrationListResource() list.ListResource {
	return &sdkListResource[structs.GitLabIntegration]{
		typeName: "spacelift_gitlab_integration", singular: "GitLab integration", plural: "GitLab integrations",
		resource:   resourceGitLabIntegration,
		predicates: vcsIntegrationPredicates("GITLAB"),
		fetchPage: vcsIntegrationFetchPage(func(ctx context.Context, client *internal.Client, id string) (*structs.GitLabIntegration, error) {
			var query struct {
				Integration *structs.GitLabIntegration `graphql:"gitlabIntegration(id: $id)"`
			}
			err := client.Query(ctx, "GitLabIntegrationRead", &query, map[string]any{"id": id})
			return query.Integration, err
		}),
		keep:     func(_ *listFilter, integration *structs.GitLabIntegration) bool { return hasULID(integration.ULID) },
		name:     func(integration *structs.GitLabIntegration) string { return integration.Name },
		populate: populateGitLabIntegration,
	}
}
