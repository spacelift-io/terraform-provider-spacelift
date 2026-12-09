package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/shurcooL/graphql"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/validations"
)

func resourceTemplate() *schema.Resource {
	return internal.WithULID("template", &schema.Resource{
		Description: "`spacelift_template` represents a Spacelift template (versioned blueprint), " +
			"which is a collection of blueprint versions that can be used to create stacks.",

		CreateContext: resourceTemplateCreate,
		ReadContext:   resourceTemplateRead,
		UpdateContext: resourceTemplateUpdate,
		DeleteContext: resourceTemplateDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Schema: map[string]*schema.Schema{
			"name": {
				Type:             schema.TypeString,
				Description:      "Name of the template",
				Required:         true,
				ValidateDiagFunc: validations.DisallowEmptyString,
			},
			"space": {
				Type:             schema.TypeString,
				Description:      "ID of the space the template is in",
				Required:         true,
				ValidateDiagFunc: validations.DisallowEmptyString,
			},
			"description": {
				Type:        schema.TypeString,
				Description: "Description of the template",
				Optional:    true,
			},
			"labels": {
				Type:        schema.TypeSet,
				Description: "Labels of the template",
				Elem: &schema.Schema{
					Type:             schema.TypeString,
					ValidateDiagFunc: validations.DisallowEmptyString,
				},
				Optional: true,
			},
			"created_at": {
				Type:        schema.TypeInt,
				Description: "Unix timestamp when the template was created",
				Computed:    true,
			},
			"updated_at": {
				Type:        schema.TypeInt,
				Description: "Unix timestamp when the template was last updated",
				Computed:    true,
			},
		},
	})
}

func resourceTemplateCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		Template structs.Template `graphql:"templateCreate(input: $input)"`
	}

	variables := map[string]any{
		"input": templateCreateInput(d),
	}

	if err := meta.(*internal.Client).Mutate(ctx, "TemplateCreate", &mutation, variables); err != nil {
		return diag.Errorf("could not create template: %v", err)
	}

	d.SetId(mutation.Template.ID)

	return resourceTemplateRead(ctx, d, meta)
}

func resourceTemplateRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var query struct {
		Template *structs.Template `graphql:"template(id: $id)"`
	}

	variables := map[string]any{
		"id": graphql.ID(d.Id()),
	}

	if err := meta.(*internal.Client).Query(ctx, "TemplateRead", &query, variables); err != nil {
		return diag.Errorf("could not query for template: %v", err)
	}

	if query.Template == nil {
		return removeFromState(d, "template")
	}

	return populateTemplate(d, query.Template)
}

func populateTemplate(d *schema.ResourceData, template *structs.Template) diag.Diagnostics {
	d.SetId(template.ID)
	if err := internal.SetULID(d, template.ULID); err != nil {
		return diag.FromErr(err)
	}

	d.Set("name", template.Name)
	d.Set("space", template.Space.ID)
	d.Set("created_at", template.CreatedAt)
	d.Set("updated_at", template.UpdatedAt)

	if template.Description == nil {
		d.Set("description", "")
	} else {
		d.Set("description", *template.Description)
	}

	labels := schema.NewSet(schema.HashString, []any{})
	for _, label := range template.Labels {
		labels.Add(label)
	}
	d.Set("labels", labels)

	return nil
}

func resourceTemplateUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		Template structs.Template `graphql:"templateUpdate(id: $id, input: $input)"`
	}

	variables := map[string]any{
		"id":    graphql.ID(d.Id()),
		"input": templateUpdateInput(d),
	}

	if err := meta.(*internal.Client).Mutate(ctx, "TemplateUpdate", &mutation, variables); err != nil {
		return diag.Errorf("could not update template: %v", err)
	}

	return resourceTemplateRead(ctx, d, meta)
}

func resourceTemplateDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		Template *structs.Template `graphql:"templateDelete(id: $id)"`
	}

	variables := map[string]any{
		"id": graphql.ID(d.Id()),
	}

	if err := meta.(*internal.Client).Mutate(ctx, "TemplateDelete", &mutation, variables); err != nil {
		return diag.Errorf("could not delete template: %v", err)
	}

	d.SetId("")

	return nil
}

func templateCreateInput(d *schema.ResourceData) structs.TemplateCreateInput {
	var input structs.TemplateCreateInput

	input.Space = graphql.ID(d.Get("space").(string))
	input.Name = graphql.String(d.Get("name").(string))

	if description, ok := d.GetOk("description"); ok {
		input.Description = toOptionalString(description)
	}

	input.Labels = []graphql.String{}

	if labelSet, ok := d.Get("labels").(*schema.Set); ok {
		for _, label := range labelSet.List() {
			input.Labels = append(input.Labels, graphql.String(label.(string)))
		}
	}

	return input
}

func templateUpdateInput(d *schema.ResourceData) structs.TemplateUpdateInput {
	var input structs.TemplateUpdateInput

	input.Space = graphql.ID(d.Get("space").(string))
	input.Name = graphql.String(d.Get("name").(string))

	if description, ok := d.GetOk("description"); ok {
		input.Description = toOptionalString(description)
	}

	input.Labels = []graphql.String{}

	if labelSet, ok := d.Get("labels").(*schema.Set); ok {
		for _, label := range labelSet.List() {
			input.Labels = append(input.Labels, graphql.String(label.(string)))
		}
	}

	return input
}
