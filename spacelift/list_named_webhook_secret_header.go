package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs/search"
)

// The API returns the names of the headers and never their values.
func NewNamedWebhookSecretHeaderListResource() list.ListResource {
	return &sdkListResource[childObject[string]]{
		typeName: "spacelift_named_webhook_secret_header", singular: "named webhook secret header", plural: "named webhook secret headers",
		resource: resourceNamedWebhookSecretHeader,
		attributes: func() map[string]listschema.Attribute {
			return childListFilterAttributes("secret headers", "named webhooks")
		},
		fetchPage: func(ctx context.Context, client *internal.Client, input search.SearchInput) ([]childObject[string], search.PageInfo, error) {
			var query struct {
				Page searchPage[structs.NamedWebhooksIntegration] `graphql:"searchNamedWebhooksIntegrations(input: $input)"`
			}
			err := client.Query(ctx, "NamedWebhookSecretHeaderList", &query, map[string]any{"input": input})
			headers := childObjects("", query.Page, func(webhook *structs.NamedWebhooksIntegration) (parentObject, []string) {
				return parentObject{ID: webhook.ID, ULID: webhook.ULID, Name: webhook.Name}, webhook.SecretHeaders
			})
			return headers, query.Page.PageInfo, err
		},
		name:     func(header *childObject[string]) string { return header.displayName(header.Object) },
		populate: populateNamedWebhookSecretHeader,
	}
}
