package spacelift

import (
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

type scheduledDeleteStackParent struct {
	parentObject
	ScheduledDeletes []structs.ScheduledStackDelete `graphql:"scheduledDeletes"`
}

func NewScheduledDeleteStackListResource() list.ListResource {
	return &sdkListResource[childObject[structs.ScheduledStackDelete]]{
		typeName: "spacelift_scheduled_delete_stack", singular: "scheduled stack deletion", plural: "scheduled stack deletions",
		resource: resourceScheduledDeleteStack,
		attributes: func() map[string]listschema.Attribute {
			return childListFilterAttributes("scheduled stack deletions", "stacks")
		},
		fetchPage: stackChildren("ScheduledDeleteStackList", func(stack *scheduledDeleteStackParent) (parentObject, []structs.ScheduledStackDelete) {
			return stack.parentObject, stack.ScheduledDeletes
		}),
		name: func(schedule *childObject[structs.ScheduledStackDelete]) string {
			return schedule.displayName(schedule.Object.ID)
		},
		populate: populateScheduledDeleteStack,
	}
}
