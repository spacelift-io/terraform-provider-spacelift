package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs/search"
)

func NewAIIntegrationListResource() list.ListResource {
	return &sdkListResource[structs.AIIntegration]{
		typeName: "spacelift_ai_integration", singular: "AI integration", plural: "AI integrations",
		resource: resourceAIIntegration,
		fetchPage: func(ctx context.Context, client *internal.Client, _ search.SearchInput) ([]structs.AIIntegration, search.PageInfo, error) {
			var query struct {
				AIIntegrations []structs.AIIntegration `graphql:"aiIntegrations"`
			}
			err := client.Query(ctx, "AIIntegrationList", &query, nil)
			return query.AIIntegrations, search.PageInfo{}, err
		},
		keep: func(filter *listFilter, integration *structs.AIIntegration) bool {
			// Spacelift-provided integrations belong to no account and have no space.
			return integration.Space != nil && filter.matches(integration.Name, integration.Space.ID, integration.Labels)
		},
		name: func(integration *structs.AIIntegration) string { return integration.Name },
		populate: func(d *schema.ResourceData, integration *structs.AIIntegration) diag.Diagnostics {
			return diag.FromErr(setAIIntegrationState(d, integration))
		},
	}
}
