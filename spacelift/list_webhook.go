package spacelift

import (
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

type webhookParent struct {
	parentObject
	Integrations *struct {
		Webhooks []structs.Webhook `graphql:"webhooks"`
	} `graphql:"integrations"`
}

func webhooks(parent *webhookParent) (parentObject, []structs.Webhook) {
	if parent.Integrations == nil {
		return parent.parentObject, nil
	}
	return parent.parentObject, parent.Integrations.Webhooks
}

func NewWebhookListResource() list.ListResource {
	return &sdkListResource[childObject[structs.Webhook]]{
		typeName: "spacelift_webhook", singular: "stack or module webhook", plural: "webhooks",
		resource: resourceWebhook,
		attributes: func() map[string]listschema.Attribute {
			return childListFilterAttributes("webhooks", "stacks and modules")
		},
		fetchPage:   stackChildren("WebhookList", webhooks),
		moreSources: []pageFetcher[childObject[structs.Webhook]]{moduleChildren("WebhookList", webhooks)},
		name: func(webhook *childObject[structs.Webhook]) string {
			return webhook.displayName(webhook.Object.Endpoint)
		},
		populate: populateWebhook,
	}
}
