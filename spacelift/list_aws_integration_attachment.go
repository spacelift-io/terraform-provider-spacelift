package spacelift

import (
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

type awsIntegrationAttachmentParent struct {
	parentObject
	AttachedAWSIntegrations []structs.StackAWSIntegrationAttachment `graphql:"attachedAwsIntegrations"`
}

func awsIntegrationAttachments(parent *awsIntegrationAttachmentParent) (parentObject, []structs.StackAWSIntegrationAttachment) {
	return parent.parentObject, parent.AttachedAWSIntegrations
}

func NewAWSIntegrationAttachmentListResource() list.ListResource {
	return &sdkListResource[childObject[structs.StackAWSIntegrationAttachment]]{
		typeName: "spacelift_aws_integration_attachment", singular: "AWS integration attachment", plural: "AWS integration attachments",
		resource: resourceAWSIntegrationAttachment,
		attributes: func() map[string]listschema.Attribute {
			return childListFilterAttributes("AWS integration attachments", "stacks and modules")
		},
		fetchPage:   stackChildren("AWSIntegrationAttachmentList", awsIntegrationAttachments),
		moreSources: []pageFetcher[childObject[structs.StackAWSIntegrationAttachment]]{moduleChildren("AWSIntegrationAttachmentList", awsIntegrationAttachments)},
		// Attachments made by an autoattach label are not resources, and get a new
		// ID on every request.
		keep: func(_ *listFilter, attachment *childObject[structs.StackAWSIntegrationAttachment]) bool {
			return !attachment.Object.IsAutoattached
		},
		name: func(attachment *childObject[structs.StackAWSIntegrationAttachment]) string {
			return attachment.displayName(attachment.Object.IntegrationID)
		},
		populate: populateAWSIntegrationAttachment,
	}
}
