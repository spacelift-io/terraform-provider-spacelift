package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

func NewAzureDevopsIntegrationListResource() list.ListResource {
	return &sdkListResource[structs.AzureDevOpsRepoIntegration]{
		typeName: "spacelift_azure_devops_integration", singular: "Azure DevOps integration", plural: "Azure DevOps integrations",
		resource:   resourceAzureDevopsIntegration,
		predicates: vcsIntegrationPredicates("AZURE_DEVOPS"),
		fetchPage: vcsIntegrationFetchPage(func(ctx context.Context, client *internal.Client, id string) (*structs.AzureDevOpsRepoIntegration, error) {
			var query struct {
				Integration *structs.AzureDevOpsRepoIntegration `graphql:"azureDevOpsRepoIntegration(id: $id)"`
			}
			err := client.Query(ctx, "AzureDevOpsIntegrationRead", &query, map[string]any{"id": id})
			return query.Integration, err
		}),
		keep: func(_ *listFilter, integration *structs.AzureDevOpsRepoIntegration) bool {
			return hasULID(integration.ULID)
		},
		name:     func(integration *structs.AzureDevOpsRepoIntegration) string { return integration.Name },
		populate: populateAzureDevopsIntegration,
	}
}
