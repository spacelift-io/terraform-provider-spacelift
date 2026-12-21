package spacelift

import (
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

type policyAttachmentParent struct {
	parentObject
	AttachedPolicies []structs.StackPolicyAttachment `graphql:"attachedPolicies"`
}

func policyAttachments(parent *policyAttachmentParent) (parentObject, []structs.StackPolicyAttachment) {
	return parent.parentObject, parent.AttachedPolicies
}

func NewPolicyAttachmentListResource() list.ListResource {
	return &sdkListResource[childObject[structs.StackPolicyAttachment]]{
		typeName: "spacelift_policy_attachment", singular: "policy attachment", plural: "policy attachments",
		resource: resourcePolicyAttachment,
		attributes: func() map[string]listschema.Attribute {
			return childListFilterAttributes("policy attachments", "stacks and modules")
		},
		fetchPage:   stackChildren("PolicyAttachmentList", policyAttachments),
		moreSources: []pageFetcher[childObject[structs.StackPolicyAttachment]]{moduleChildren("PolicyAttachmentList", policyAttachments)},
		// Attachments made by an autoattach label are not resources, and get a new
		// ID on every request.
		keep: func(_ *listFilter, attachment *childObject[structs.StackPolicyAttachment]) bool {
			return !attachment.Object.IsAutoattached
		},
		name: func(attachment *childObject[structs.StackPolicyAttachment]) string {
			return attachment.displayName(attachment.Object.PolicyID)
		},
		populate: populatePolicyAttachment,
	}
}
