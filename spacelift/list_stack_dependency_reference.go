package spacelift

import (
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

type stackDependencyReferenceParent struct {
	parentObject
	DependsOn []struct {
		ID         string                             `graphql:"id"`
		References []structs.StackDependencyReference `graphql:"references"`
	} `graphql:"dependsOn"`
}

func NewStackDependencyReferenceListResource() list.ListResource {
	return &sdkListResource[childObject[stackDependencyReference]]{
		typeName: "spacelift_stack_dependency_reference", singular: "stack dependency reference", plural: "stack dependency references",
		resource: resourceStackDependencyReference,
		attributes: func() map[string]listschema.Attribute {
			return childListFilterAttributes("dependency references", "stacks")
		},
		fetchPage: stackChildren("StackDependencyReferenceList", func(stack *stackDependencyReferenceParent) (parentObject, []stackDependencyReference) {
			var references []stackDependencyReference
			for _, dependency := range stack.DependsOn {
				for _, reference := range dependency.References {
					references = append(references, stackDependencyReference{DependencyID: dependency.ID, StackDependencyReference: reference})
				}
			}
			return stack.parentObject, references
		}),
		name: func(reference *childObject[stackDependencyReference]) string {
			return reference.displayName(reference.Object.InputName)
		},
		populate: populateStackDependencyReference,
	}
}
