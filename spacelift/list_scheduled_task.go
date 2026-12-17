package spacelift

import (
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

type scheduledTaskParent struct {
	parentObject
	ScheduledTasks []structs.ScheduledTask `graphql:"scheduledTasks"`
}

func NewScheduledTaskListResource() list.ListResource {
	return &sdkListResource[childObject[structs.ScheduledTask]]{
		typeName: "spacelift_scheduled_task", singular: "scheduled task", plural: "scheduled tasks",
		resource: resourceScheduledTask,
		attributes: func() map[string]listschema.Attribute {
			return childListFilterAttributes("scheduled tasks", "stacks")
		},
		fetchPage: stackChildren("ScheduledTaskList", func(stack *scheduledTaskParent) (parentObject, []structs.ScheduledTask) {
			return stack.parentObject, stack.ScheduledTasks
		}),
		name: func(schedule *childObject[structs.ScheduledTask]) string {
			return schedule.displayName(string(schedule.Object.Command))
		},
		populate: populateScheduledTask,
	}
}
