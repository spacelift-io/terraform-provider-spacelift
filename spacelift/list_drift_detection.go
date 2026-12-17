package spacelift

import (
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

type driftDetectionParent struct {
	parentObject
	Integrations *struct {
		DriftDetection structs.DriftDetectionIntegration `graphql:"driftDetection"`
	} `graphql:"integrations"`
}

func NewDriftDetectionListResource() list.ListResource {
	return &sdkListResource[childObject[structs.DriftDetectionIntegration]]{
		typeName: "spacelift_drift_detection", singular: "drift detection configuration", plural: "drift detection configurations",
		resource: resourceDriftDetection,
		attributes: func() map[string]listschema.Attribute {
			return childListFilterAttributes("drift detection configurations", "stacks")
		},
		fetchPage: stackChildren("DriftDetectionList", func(stack *driftDetectionParent) (parentObject, []structs.DriftDetectionIntegration) {
			// A stack without drift detection has no schedule.
			if stack.Integrations == nil || len(stack.Integrations.DriftDetection.Schedule) == 0 {
				return stack.parentObject, nil
			}
			return stack.parentObject, []structs.DriftDetectionIntegration{stack.Integrations.DriftDetection}
		}),
		name: func(driftDetection *childObject[structs.DriftDetectionIntegration]) string {
			return driftDetection.Parent.Name
		},
		populate: populateDriftDetection,
	}
}
