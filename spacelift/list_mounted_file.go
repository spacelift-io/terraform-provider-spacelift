package spacelift

import (
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

func NewMountedFileListResource() list.ListResource {
	return &sdkListResource[childObject[structs.ConfigElement]]{
		typeName: "spacelift_mounted_file", singular: "mounted file", plural: "mounted files",
		resource: resourceMountedFile,
		attributes: func() map[string]listschema.Attribute {
			return childListFilterAttributes("mounted files", "stacks, modules and contexts")
		},
		fetchPage: stackChildren("MountedFileList", configElements),
		moreSources: []pageFetcher[childObject[structs.ConfigElement]]{
			moduleChildren("MountedFileList", configElements),
			contextChildren("MountedFileList", configElements),
		},
		keep: func(_ *listFilter, file *childObject[structs.ConfigElement]) bool {
			return file.Object.Type == "FILE_MOUNT"
		},
		name:     func(file *childObject[structs.ConfigElement]) string { return file.displayName(file.Object.ID) },
		populate: populateMountedFileResource,
	}
}
