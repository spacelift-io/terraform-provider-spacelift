package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/pkg/errors"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs/search"
)

// parentObject is the stack, module or context that child objects hang off.
type parentObject struct {
	ID   string `graphql:"id"`
	ULID string `graphql:"ulid"`
	Name string `graphql:"name"`
}

// childObject is an object the API has no query for: it is read and listed
// through its parent.
type childObject[T any] struct {
	// "stack", "module" or "context", as resource IDs spell it. Empty for other
	// kinds of parent.
	ParentType string
	Parent     parentObject
	Object     T
}

// setParentID sets stack_id, module_id or context_id.
func (c *childObject[T]) setParentID(d *schema.ResourceData) {
	d.Set(c.ParentType+"_id", c.Parent.ID)
}

func (c *childObject[T]) displayName(name string) string {
	return c.Parent.Name + " / " + name
}

// projectULID selects the ULID of the stack or module that $project names.
type projectULID struct {
	Stack *struct {
		ULID string `graphql:"ulid"`
	} `graphql:"stack(id: $project)"`
	Module *struct {
		ULID string `graphql:"ulid"`
	} `graphql:"module(id: $project)"`
}

func projectType(isModule bool) string {
	if isModule {
		return "module"
	}
	return "stack"
}

func (p projectULID) ulid() string {
	if p.Module != nil {
		return p.Module.ULID
	}
	if p.Stack != nil {
		return p.Stack.ULID
	}
	return ""
}

// projectByULID reads the stack or module with this ULID as N, and says which
// of the two it is.
func projectByULID[N any](ctx context.Context, meta any, ulid string) (string, *N, error) {
	var query struct {
		Stack  *N `graphql:"stack(id: $id)"`
		Module *N `graphql:"module(id: $id)"`
	}

	if err := meta.(*internal.Client).Query(ctx, "ProjectByULID", &query, map[string]any{"id": toID(ulid)}); err != nil {
		return "", nil, errors.Wrap(err, "could not query for stack or module")
	}

	switch {
	case query.Module != nil:
		return "module", query.Module, nil
	case query.Stack != nil:
		return "stack", query.Stack, nil
	default:
		return "", nil, errors.Errorf("no stack or module has the ULID %s", ulid)
	}
}

// stackImportID is for children of a stack whose ID is <stack>/<child>.
func stackImportID(childAttribute string) internal.ImportID {
	return func(ctx context.Context, identity map[string]string, meta any) (string, error) {
		_, stack, err := projectByULID[parentObject](ctx, meta, identity["stack_ulid"])
		if err != nil {
			return "", err
		}

		return stack.ID + "/" + identity[childAttribute], nil
	}
}

// attachmentImportID is for attachments, which are imported as
// <attached object>/<stack or module>. The attached object's ID is not in the
// identity, so the attachment is looked up under its stack or module.
func attachmentImportID[N, A any](attachments func(project *N) (parentObject, []A), ids func(attachment *A) (id, attachedID string)) internal.ImportID {
	return func(ctx context.Context, identity map[string]string, meta any) (string, error) {
		_, node, err := projectByULID[N](ctx, meta, identity["stack_ulid"])
		if err != nil {
			return "", err
		}

		project, own := attachments(node)
		for i := range own {
			if id, attachedID := ids(&own[i]); id == identity["attachment_id"] {
				return attachedID + "/" + project.ID, nil
			}
		}

		return "", errors.Errorf("attachment %s not found on %s", identity["attachment_id"], project.ID)
	}
}

// configElementImportID is for environment variables and mounted files, which
// are imported as <stack, module or context>/<parent>/<name>.
func configElementImportID(nameAttribute string) internal.ImportID {
	return func(ctx context.Context, identity map[string]string, meta any) (string, error) {
		var query struct {
			Stack   *parentObject `graphql:"stack(id: $id)"`
			Module  *parentObject `graphql:"module(id: $id)"`
			Context *parentObject `graphql:"context(id: $id)"`
		}

		ulid := identity["parent_ulid"]
		if err := meta.(*internal.Client).Query(ctx, "ConfigElementParentByULID", &query, map[string]any{"id": toID(ulid)}); err != nil {
			return "", errors.Wrap(err, "could not query for stack, module or context")
		}

		name := identity[nameAttribute]
		switch {
		case query.Module != nil:
			return "module/" + query.Module.ID + "/" + name, nil
		case query.Stack != nil:
			return "stack/" + query.Stack.ID + "/" + name, nil
		case query.Context != nil:
			return "context/" + query.Context.ID + "/" + name, nil
		default:
			return "", errors.Errorf("no stack, module or context has the ULID %s", ulid)
		}
	}
}

// stackChildren lists the children of every stack. N is what the search
// selects from each stack: a parentObject and the children.
func stackChildren[N, T any](operation string, children func(stack *N) (parentObject, []T)) pageFetcher[childObject[T]] {
	return func(ctx context.Context, client *internal.Client, input search.SearchInput) ([]childObject[T], search.PageInfo, error) {
		var query struct {
			Page searchPage[N] `graphql:"searchStacks(input: $input)"`
		}
		err := client.Query(ctx, operation, &query, map[string]any{"input": input})
		return childObjects("stack", query.Page, children), query.Page.PageInfo, err
	}
}

func moduleChildren[N, T any](operation string, children func(module *N) (parentObject, []T)) pageFetcher[childObject[T]] {
	return func(ctx context.Context, client *internal.Client, input search.SearchInput) ([]childObject[T], search.PageInfo, error) {
		var query struct {
			Page searchPage[N] `graphql:"searchModules(input: $input)"`
		}
		err := client.Query(ctx, operation, &query, map[string]any{"input": input})
		return childObjects("module", query.Page, children), query.Page.PageInfo, err
	}
}

func contextChildren[N, T any](operation string, children func(context *N) (parentObject, []T)) pageFetcher[childObject[T]] {
	return func(ctx context.Context, client *internal.Client, input search.SearchInput) ([]childObject[T], search.PageInfo, error) {
		var query struct {
			Page searchPage[N] `graphql:"searchContexts(input: $input)"`
		}
		err := client.Query(ctx, operation, &query, map[string]any{"input": input})
		return childObjects("context", query.Page, children), query.Page.PageInfo, err
	}
}

func childObjects[N, T any](parentType string, page searchPage[N], children func(parent *N) (parentObject, []T)) []childObject[T] {
	var objects []childObject[T]
	for i := range page.Edges {
		parent, own := children(&page.Edges[i].Node)
		if !hasULID(parent.ULID) {
			continue
		}

		for _, object := range own {
			objects = append(objects, childObject[T]{ParentType: parentType, Parent: parent, Object: object})
		}
	}
	return objects
}
