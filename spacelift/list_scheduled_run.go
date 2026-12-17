package spacelift

import (
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

type scheduledRunParent struct {
	parentObject
	ScheduledRuns []structs.ScheduledRun `graphql:"scheduledRuns"`
}

func NewScheduledRunListResource() list.ListResource {
	return &sdkListResource[childObject[structs.ScheduledRun]]{
		typeName: "spacelift_scheduled_run", singular: "scheduled run", plural: "scheduled runs",
		resource: resourceScheduledRun,
		attributes: func() map[string]listschema.Attribute {
			return childListFilterAttributes("scheduled runs", "stacks")
		},
		fetchPage: stackChildren("ScheduledRunList", func(stack *scheduledRunParent) (parentObject, []structs.ScheduledRun) {
			return stack.parentObject, stack.ScheduledRuns
		}),
		name: func(schedule *childObject[structs.ScheduledRun]) string {
			return schedule.displayName(schedule.Object.Name)
		},
		populate: populateScheduledRun,
	}
}
