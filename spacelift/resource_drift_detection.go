package spacelift

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/pkg/errors"
	"github.com/shurcooL/graphql"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/validations"
)

func resourceDriftDetection() *schema.Resource {
	return internal.WithIdentity(&schema.Resource{
		Description: "" +
			"`spacelift_drift_detection` represents a Drift Detection configuration " +
			"for a Stack. It will trigger a proposed run on the given schedule, which you can " +
			"listen for using run state webhooks. If reconcile is true, then a tracked run " +
			"will be triggered when drift is detected.",

		CreateContext: resourceDriftDetectionCreate,
		ReadContext:   resourceDriftDetectionRead,
		UpdateContext: resourceDriftDetectionUpdate,
		DeleteContext: resourceDriftDetectionDelete,

		Importer: &schema.ResourceImporter{StateContext: importIntegration},

		Schema: map[string]*schema.Schema{
			"reconcile": {
				Type:        schema.TypeBool,
				Description: "Whether a tracked run should be triggered when drift is detected.",
				Optional:    true,
			},
			"ignore_state": {
				Type:        schema.TypeBool,
				Description: "Controls whether drift detection should be performed on a stack in any final state instead of just 'Finished'.",
				Optional:    true,
			},
			"stack_id": {
				Type:             schema.TypeString,
				Description:      "ID of the stack for which to set up drift detection",
				Required:         true,
				ForceNew:         true,
				ValidateDiagFunc: validations.DisallowEmptyString,
			},
			"schedule": {
				Type: schema.TypeList,
				Elem: &schema.Schema{
					Type:             schema.TypeString,
					ValidateDiagFunc: validations.DisallowEmptyString,
				},
				MinItems:    1,
				Description: "List of cron schedule expressions based on which drift detection should be triggered.",
				Required:    true,
			},
			"timezone": {
				Type:        schema.TypeString,
				Description: "Timezone in which the schedule is expressed. Defaults to `UTC`.",
				Optional:    true,
				Default:     "UTC",
			},
			"stack_ulid": {
				Type:        schema.TypeString,
				Description: "ULID of the stack the drift detection belongs to",
				Computed:    true,
			},
		},
	}, driftDetectionImportID, "stack_ulid")
}

func driftDetectionImportID(ctx context.Context, identity map[string]string, meta any) (string, error) {
	_, stack, err := projectByULID[parentObject](ctx, meta, identity["stack_ulid"])
	if err != nil {
		return "", err
	}

	return "stack/" + stack.ID, nil
}

func resourceDriftDetectionCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		CreateDriftDetectionIntegration struct {
			Reconcile   bool     `graphql:"reconcile"`
			IgnoreState bool     `graphql:"ignoreState"`
			Schedule    []string `graphql:"schedule"`
			Timezone    string   `graphql:"timezone"`
		} `graphql:"stackIntegrationDriftDetectionCreate(stack: $stack, input: $input)"`
	}

	var scheduleExpressions []graphql.String
	for _, expr := range d.Get("schedule").([]any) {
		scheduleExpressions = append(scheduleExpressions, graphql.String(expr.(string)))
	}

	stackID := d.Get("stack_id").(string)

	variables := map[string]any{
		"stack": toID(stackID),
		"input": structs.DriftDetectionIntegrationInput{
			Reconcile:   graphql.Boolean(d.Get("reconcile").(bool)),
			IgnoreState: graphql.Boolean(d.Get("ignore_state").(bool)),
			Schedule:    scheduleExpressions,
			Timezone:    new(graphql.String(d.Get("timezone").(string))),
		},
	}

	if err := meta.(*internal.Client).Mutate(ctx, "DriftDetectionCreate", &mutation, variables); err != nil {
		return diag.Errorf("could not create drift detection integration for the stack: %v", err)
	}

	d.SetId(stackID)

	return resourceDriftDetectionRead(ctx, d, meta)
}

func resourceDriftDetectionUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		UpdateDriftDetectionIntegration struct {
			Reconcile   bool     `graphql:"reconcile"`
			IgnoreState bool     `graphql:"ignoreState"`
			Schedule    []string `graphql:"schedule"`
			Timezone    string   `graphql:"timezone"`
		} `graphql:"stackIntegrationDriftDetectionUpdate(stack: $stack, input: $input)"`
	}

	var scheduleExpressions []graphql.String
	for _, expr := range d.Get("schedule").([]any) {
		scheduleExpressions = append(scheduleExpressions, graphql.String(expr.(string)))
	}

	stackID := d.Get("stack_id").(string)

	variables := map[string]any{
		"stack": toID(stackID),
		"input": structs.DriftDetectionIntegrationInput{
			Reconcile:   graphql.Boolean(d.Get("reconcile").(bool)),
			IgnoreState: graphql.Boolean(d.Get("ignore_state").(bool)),
			Schedule:    scheduleExpressions,
			Timezone:    new(graphql.String(d.Get("timezone").(string))),
		},
	}

	if err := meta.(*internal.Client).Mutate(ctx, "DriftDetectionUpdate", &mutation, variables); err != nil {
		return diag.Errorf("could not update drift detection integration for the stack: %v", err)
	}

	return resourceDriftDetectionRead(ctx, d, meta)
}

func resourceDriftDetectionRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	driftDetection, _, err := stackDriftDetection(ctx, d.Id(), meta)
	if err != nil {
		return diag.FromErr(err)
	}

	if driftDetection == nil {
		return removeFromState(d, "drift detection")
	}

	return populateDriftDetection(d, driftDetection)
}

func resourceDriftDetectionDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var mutation struct {
		DeleteDriftDetectionIntegration struct {
			Deleted bool `graphql:"deleted"`
		} `graphql:"stackIntegrationDriftDetectionDelete(stack: $stack)"`
	}

	variables := map[string]any{"stack": toID(d.Id())}

	if err := meta.(*internal.Client).Mutate(ctx, "DriftDetectionDelete", &mutation, variables); err != nil {
		return diag.Errorf("could not delete drift detection integration for stack: %v", err)
	}

	d.SetId("")

	return nil
}

// stackDriftDetection returns the drift detection of a stack. When there is
// none, it returns nil and what is missing.
func stackDriftDetection(ctx context.Context, stackID string, meta any) (*childObject[structs.DriftDetectionIntegration], string, error) {
	var query struct {
		Stack *struct {
			ULID         string `graphql:"ulid"`
			Integrations *struct {
				DriftDetection structs.DriftDetectionIntegration `graphql:"driftDetection"`
			} `graphql:"integrations"`
		} `graphql:"stack(id: $id)"`
	}

	variables := map[string]any{"id": toID(stackID)}

	if err := meta.(*internal.Client).Query(ctx, "StackDriftDetectionRead", &query, variables); err != nil {
		return nil, "", errors.Wrap(err, "could not query for stack")
	}

	if query.Stack == nil {
		return nil, "stack not found", nil
	}

	// Schedule(s) has/have to be set for the drift detection integration
	if query.Stack.Integrations == nil || len(query.Stack.Integrations.DriftDetection.Schedule) == 0 {
		return nil, "drift detection integration not found", nil
	}

	return &childObject[structs.DriftDetectionIntegration]{
		ParentType: "stack",
		Parent:     parentObject{ID: stackID, ULID: query.Stack.ULID},
		Object:     query.Stack.Integrations.DriftDetection,
	}, "", nil
}

func populateDriftDetection(d *schema.ResourceData, driftDetection *childObject[structs.DriftDetectionIntegration]) diag.Diagnostics {
	d.SetId(driftDetection.Parent.ID)
	driftDetection.setParentID(d)
	if err := internal.SetIdentityAttributes(d, map[string]string{"stack_ulid": driftDetection.Parent.ULID}); err != nil {
		return diag.FromErr(err)
	}

	return populateDriftDetectionSettings(d, &driftDetection.Object)
}

func populateDriftDetectionSettings(d *schema.ResourceData, integration *structs.DriftDetectionIntegration) diag.Diagnostics {
	d.Set("reconcile", integration.Reconcile)
	d.Set("timezone", integration.Timezone)
	d.Set("ignore_state", integration.IgnoreState)

	schedule := make([]any, len(integration.Schedule))
	for i, expr := range integration.Schedule {
		schedule[i] = expr
	}
	if err := d.Set("schedule", schedule); err != nil {
		return diag.Errorf("error setting schedule (resource): %v", err)
	}

	return nil
}
