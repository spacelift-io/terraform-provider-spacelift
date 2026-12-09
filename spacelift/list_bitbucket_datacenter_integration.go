package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

func NewBitbucketDatacenterIntegrationListResource() list.ListResource {
	return &sdkListResource[structs.BitbucketDatacenterIntegration]{
		typeName: "spacelift_bitbucket_datacenter_integration", singular: "Bitbucket Datacenter integration", plural: "Bitbucket Datacenter integrations",
		resource:   resourceBitbucketDatacenterIntegration,
		predicates: vcsIntegrationPredicates("BITBUCKET_DATACENTER"),
		fetchPage: vcsIntegrationFetchPage(func(ctx context.Context, client *internal.Client, id string) (*structs.BitbucketDatacenterIntegration, error) {
			var query struct {
				Integration *structs.BitbucketDatacenterIntegration `graphql:"bitbucketDatacenterIntegration(id: $id)"`
			}
			err := client.Query(ctx, "BitbucketDatacenterIntegrationRead", &query, map[string]any{"id": id})
			return query.Integration, err
		}),
		keep: func(_ *listFilter, integration *structs.BitbucketDatacenterIntegration) bool {
			return hasULID(integration.ULID)
		},
		name:     func(integration *structs.BitbucketDatacenterIntegration) string { return integration.Name },
		populate: populateBitbucketDatacenterIntegration,
	}
}
