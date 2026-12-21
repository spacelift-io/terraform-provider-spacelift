package spacelift

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/pkg/errors"
	"github.com/shurcooL/graphql"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/validations"
)

func resourceNamedWebhookSecretHeader() *schema.Resource {
	return internal.WithIdentity(&schema.Resource{
		Description: "" +
			"`spacelift_named_webhook_secret_header` represents secret key value combination used as a custom header" +
			"when delivering webhook requests. It depends on `spacelift_named_webhook` resource which should exist.",

		CreateContext: resourceNamedWebhookSecretHeaderCreate,
		ReadContext:   resourceNamedWebhookSecretHeaderRead,
		DeleteContext: resourceNamedWebhookSecretHeaderDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Schema: map[string]*schema.Schema{
			"webhook_id": {
				Type:        schema.TypeString,
				Description: "ID of the stack on which the environment variable is defined",
				Required:    true,
				ForceNew:    true,
			},
			"key": {
				Type:             schema.TypeString,
				Description:      "key for the header",
				Required:         true,
				ValidateDiagFunc: validations.DisallowEmptyString,
				ForceNew:         true,
			},
			"webhook_ulid": {
				Type:        schema.TypeString,
				Description: "ULID of the named webhook the header is set on",
				Computed:    true,
			},
			"value": {
				Type:             schema.TypeString,
				Description:      "value for the header",
				DiffSuppressFunc: suppressValueChange,
				Optional:         true,
				Sensitive:        true,
				ForceNew:         true,
				Deprecated:       "`value` is deprecated. Please use value_wo in combination with value_wo_version",
				ConflictsWith:    []string{"value_wo", "value_wo_version"},
				AtLeastOneOf:     []string{"value", "value_wo"},
			},
			"value_wo": {
				Type:          schema.TypeString,
				Description:   "Value for the header. The value is not stored in the state. Modify value_wo_version to trigger an update. This field requires Terraform/OpenTofu 1.11+.",
				Sensitive:     true,
				Optional:      true,
				WriteOnly:     true,
				ConflictsWith: []string{"value"},
				RequiredWith:  []string{"value_wo_version"},
				AtLeastOneOf:  []string{"value", "value_wo"},
			},
			"value_wo_version": {
				Type:          schema.TypeString,
				Description:   "Used together with value_wo to trigger an update to the value of for the header. Increment this value when an update to value_wo is required. This field requires Terraform/OpenTofu 1.11+.",
				Optional:      true,
				ForceNew:      true,
				ConflictsWith: []string{"value"},
				RequiredWith:  []string{"value_wo"},
			},
		},
	}, namedWebhookSecretHeaderImportID, "webhook_ulid", "key")
}

func namedWebhookSecretHeaderImportID(ctx context.Context, identity map[string]string, meta any) (string, error) {
	var query struct {
		Webhook *struct {
			ID string `graphql:"id"`
		} `graphql:"namedWebhooksIntegration(id: $id)"`
	}

	if err := meta.(*internal.Client).Query(ctx, "NamedWebhookByULID", &query, map[string]any{"id": toID(identity["webhook_ulid"])}); err != nil {
		return "", errors.Wrap(err, "could not query for named webhook")
	}

	if query.Webhook == nil {
		return "", errors.Errorf("no named webhook has the ULID %s", identity["webhook_ulid"])
	}

	return query.Webhook.ID + "/" + identity["key"], nil
}

func resourceNamedWebhookSecretHeaderCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	value, diags := internal.ExtractWriteOnlyField("value", "value_wo", "value_wo_version", d)
	if diags != nil {
		return diags
	}

	var mutation struct {
		WebhooksIntegration struct {
			ID string `graphql:"id"`
		} `graphql:"namedWebhooksIntegrationSetHeaders(id: $id, input: $input)"`
	}

	webhookID, _ := d.GetOk("webhook_id")
	variables := map[string]any{
		"id": toID(webhookID),
		"input": structs.NamedWebhookHeaderInput{
			Entries: []structs.KeyValuePair{
				{
					Key:   d.Get("key").(string),
					Value: value,
				},
			},
		},
	}

	var ret diag.Diagnostics
	if err := meta.(*internal.Client).Mutate(ctx, "NamedWebhookSecretHeaderSet", &mutation, variables); err != nil {
		ret = diag.Errorf("could not set secret header: %v", internal.FromSpaceliftError(err))
	}

	d.SetId(fmt.Sprintf("%s/%s", d.Get("webhook_id"), d.Get("key")))

	return append(ret, resourceNamedWebhookSecretHeaderRead(ctx, d, meta)...)
}

func resourceNamedWebhookSecretHeaderRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	idParts := strings.SplitN(d.Id(), "/", 2)
	if len(idParts) != 2 {
		return diag.Errorf("unexpected resource ID: %s", d.Id())
	}

	var query struct {
		Webhook *structs.NamedWebhooksIntegration `graphql:"namedWebhooksIntegration(id: $id)"`
	}

	resourceID, variableKey := idParts[0], idParts[1]

	variables := map[string]any{"id": graphql.ID(resourceID)}
	if err := meta.(*internal.Client).Query(ctx, "GetNamedWebhook", &query, variables); err != nil {
		return diag.Errorf("could not query for named webhook: %v", err)
	}

	if query.Webhook == nil {
		return removeFromState(d, "named webhook secret header")
	}

	// If we didn't fail adding the key this should never happen.
	if !slices.Contains(query.Webhook.SecretHeaders, variableKey) {
		return removeFromState(d, "named webhook secret header")
	}

	return populateNamedWebhookSecretHeader(d, &childObject[string]{
		Parent: parentObject{ID: resourceID, ULID: query.Webhook.ULID},
		Object: variableKey,
	})
}

func populateNamedWebhookSecretHeader(d *schema.ResourceData, header *childObject[string]) diag.Diagnostics {
	d.SetId(header.Parent.ID + "/" + header.Object)
	d.Set("webhook_id", header.Parent.ID)

	return diag.FromErr(internal.SetIdentityAttributes(d, map[string]string{"webhook_ulid": header.Parent.ULID, "key": header.Object}))
}

func resourceNamedWebhookSecretHeaderDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	idParts := strings.SplitN(d.Id(), "/", 2)
	if len(idParts) != 2 {
		return diag.Errorf("unexpected resource ID: %s", d.Id())
	}

	var mutation struct {
		WebhooksIntegration struct {
			ID string `graphql:"id"`
		} `graphql:"namedWebhooksIntegrationDeleteHeaders(id: $id, headerKeys: $headerKeys)"`
	}

	resourceID, variableKey := idParts[0], idParts[1]
	variables := map[string]any{
		"id":         toID(resourceID),
		"headerKeys": []graphql.String{graphql.String(variableKey)},
	}

	if err := meta.(*internal.Client).Mutate(ctx, "NamedWebhookSecretHeaderDelete", &mutation, variables); err != nil {
		return diag.Errorf("could not delete named webhook: %v", internal.FromSpaceliftError(err))
	}

	d.SetId("")
	return nil
}
