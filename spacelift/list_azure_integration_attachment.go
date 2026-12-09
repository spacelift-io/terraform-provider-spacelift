package spacelift

import (
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

type azureIntegrationAttachmentParent struct {
	parentObject
	AttachedAzureIntegrations []structs.StackAzureIntegrationAttachment `graphql:"attachedAzureIntegrations"`
}

func azureIntegrationAttachments(parent *azureIntegrationAttachmentParent) (parentObject, []structs.StackAzureIntegrationAttachment) {
	return parent.parentObject, parent.AttachedAzureIntegrations
}

func NewAzureIntegrationAttachmentListResource() list.ListResource {
	return &sdkListResource[childObject[structs.StackAzureIntegrationAttachment]]{
		typeName: "spacelift_azure_integration_attachment", singular: "Azure integration attachment", plural: "Azure integration attachments",
		resource: resourceAzureIntegrationAttachment,
		attributes: func() map[string]listschema.Attribute {
			return childListFilterAttributes("Azure integration attachments", "stacks and modules")
		},
		fetchPage:   stackChildren("AzureIntegrationAttachmentList", azureIntegrationAttachments),
		moreSources: []pageFetcher[childObject[structs.StackAzureIntegrationAttachment]]{moduleChildren("AzureIntegrationAttachmentList", azureIntegrationAttachments)},
		// Attachments made by an autoattach label are not resources, and get a new
		// ID on every request.
		keep: func(_ *listFilter, attachment *childObject[structs.StackAzureIntegrationAttachment]) bool {
			return !attachment.Object.IsAutoattached
		},
		name: func(attachment *childObject[structs.StackAzureIntegrationAttachment]) string {
			return attachment.displayName(attachment.Object.IntegrationID)
		},
		populate: populateAzureIntegrationAttachment,
	}
}
