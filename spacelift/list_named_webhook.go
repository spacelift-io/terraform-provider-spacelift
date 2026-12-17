package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs/search"
)

func NewNamedWebhookListResource() list.ListResource {
	return &sdkListResource[structs.NamedWebhooksIntegration]{
		typeName: "spacelift_named_webhook", singular: "named webhook", plural: "named webhooks",
		resource: resourceNamedWebhook,
		fetchPage: func(ctx context.Context, client *internal.Client, input search.SearchInput) ([]structs.NamedWebhooksIntegration, search.PageInfo, error) {
			var query struct {
				Page searchPage[structs.NamedWebhooksIntegration] `graphql:"searchNamedWebhooksIntegrations(input: $input)"`
			}
			err := client.Query(ctx, "NamedWebhookList", &query, map[string]any{"input": input})
			return query.Page.nodes(), query.Page.PageInfo, err
		},
		keep:     func(_ *listFilter, webhook *structs.NamedWebhooksIntegration) bool { return hasULID(webhook.ULID) },
		name:     func(webhook *structs.NamedWebhooksIntegration) string { return webhook.Name },
		populate: populateNamedWebhook,
	}
}
