package spacelift

import (
	"context"
	"fmt"

	fwdiag "github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/shurcooL/graphql"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs/search"
)

var _ list.ListResourceWithConfigure = &stackDependencyListResource{}

type stackDependencyParent struct {
	parentObject
	DependsOn []structs.StackDependency `graphql:"dependsOn"`
}

// stackDependencyListResource lists stack dependencies. The resource is a
// Plugin Framework one, so sdkListResource does not fit.
type stackDependencyListResource struct {
	client *internal.Client
}

func NewStackDependencyListResource() list.ListResource { return &stackDependencyListResource{} }

func (l *stackDependencyListResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "spacelift_stack_dependency"
}

func (l *stackDependencyListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema = listschema.Schema{
		Description: "Lists every stack dependency in the account.",
		Attributes:  childListFilterAttributes("dependencies", "stacks"),
	}
}

func (l *stackDependencyListResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// ProviderData is nil during schema-validation walks.
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*internal.Client)
	if !ok {
		resp.Diagnostics.AddError("unexpected provider data", fmt.Sprintf("expected *internal.Client, got %T", req.ProviderData))
		return
	}
	l.client = client
}

func (l *stackDependencyListResource) List(ctx context.Context, req list.ListRequest, stream *list.ListResultsStream) {
	const errorSummary = "could not list stack dependencies"

	if l.client == nil {
		var diags fwdiag.Diagnostics
		diags.AddError(errorSummary, "provider is not configured")
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}

	filter, diags := newListFilter(ctx, l.client, req.Config, "space_id")
	if diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}
	predicates := filter.predicates()

	fetchPage := stackChildren("StackDependencyList", func(stack *stackDependencyParent) (parentObject, []structs.StackDependency) {
		return stack.parentObject, stack.DependsOn
	})

	stream.Results = func(push func(list.ListResult) bool) {
		input := search.SearchInput{First: graphql.NewInt(listPageSize), Predicates: &predicates}
		var count int64

		for {
			dependencies, pageInfo, err := fetchPage(ctx, l.client, input)
			if err != nil {
				result := req.NewListResult(ctx)
				result.Diagnostics.AddError(errorSummary, err.Error())
				push(result)
				return
			}

			for i := range dependencies {
				var model stackDependencyModel
				model.setFromDependency(&dependencies[i])

				result := req.NewListResult(ctx)
				result.DisplayName = dependencies[i].displayName(dependencies[i].Object.DependsOnStack.ID)
				result.Diagnostics.Append(result.Identity.Set(ctx, model.identity())...)
				if req.IncludeResource {
					result.Diagnostics.Append(result.Resource.Set(ctx, model)...)
				}
				if !push(result) || result.Diagnostics.HasError() {
					return
				}

				if count++; req.Limit > 0 && count >= req.Limit {
					return
				}
			}

			if !pageInfo.HasNextPage {
				return
			}

			after := graphql.String(pageInfo.EndCursor)
			input.After = &after
		}
	}
}
