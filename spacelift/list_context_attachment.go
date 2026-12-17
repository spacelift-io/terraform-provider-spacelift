package spacelift

import (
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

type contextAttachmentParent struct {
	parentObject
	AttachedContexts []structs.StackContextAttachment `graphql:"attachedContexts"`
}

func contextAttachments(parent *contextAttachmentParent) (parentObject, []structs.StackContextAttachment) {
	return parent.parentObject, parent.AttachedContexts
}

func NewContextAttachmentListResource() list.ListResource {
	return &sdkListResource[childObject[structs.StackContextAttachment]]{
		typeName: "spacelift_context_attachment", singular: "context attachment", plural: "context attachments",
		resource: resourceContextAttachment,
		attributes: func() map[string]listschema.Attribute {
			return childListFilterAttributes("context attachments", "stacks and modules")
		},
		fetchPage:   stackChildren("ContextAttachmentList", contextAttachments),
		moreSources: []pageFetcher[childObject[structs.StackContextAttachment]]{moduleChildren("ContextAttachmentList", contextAttachments)},
		// Attachments made by an autoattach label are not resources, and get a new
		// ID on every request.
		keep: func(_ *listFilter, attachment *childObject[structs.StackContextAttachment]) bool {
			return !attachment.Object.IsAutoattached
		},
		name: func(attachment *childObject[structs.StackContextAttachment]) string {
			return attachment.displayName(attachment.Object.ContextID)
		},
		populate: populateContextAttachment,
	}
}
