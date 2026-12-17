package spacelift

import (
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

type configParent struct {
	parentObject
	Config []structs.ConfigElement `graphql:"config"`
}

// configElements returns both the environment variables and the mounted files
// of a stack, module or context.
func configElements(parent *configParent) (parentObject, []structs.ConfigElement) {
	return parent.parentObject, parent.Config
}

func NewEnvironmentVariableListResource() list.ListResource {
	return &sdkListResource[childObject[structs.ConfigElement]]{
		typeName: "spacelift_environment_variable", singular: "environment variable", plural: "environment variables",
		resource: resourceEnvironmentVariable,
		attributes: func() map[string]listschema.Attribute {
			return childListFilterAttributes("environment variables", "stacks, modules and contexts")
		},
		fetchPage: stackChildren("EnvironmentVariableList", configElements),
		moreSources: []pageFetcher[childObject[structs.ConfigElement]]{
			moduleChildren("EnvironmentVariableList", configElements),
			contextChildren("EnvironmentVariableList", configElements),
		},
		keep: func(_ *listFilter, variable *childObject[structs.ConfigElement]) bool {
			return variable.Object.Type == "ENVIRONMENT_VARIABLE"
		},
		name: func(variable *childObject[structs.ConfigElement]) string {
			return variable.displayName(variable.Object.ID)
		},
		populate: populateEnvironmentVariableResource,
	}
}
