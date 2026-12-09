package internal

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/pkg/errors"
)

// ImportID returns the ID the resource's importer takes for an identity.
type ImportID func(ctx context.Context, identity map[string]string, meta any) (string, error)

// WithIdentity gives the resource an identity made of these attributes, each
// of them an attribute of the resource as well. Importing by identity turns
// the identity into an ID with importID and then imports by that ID, so state
// is the same either way.
func WithIdentity(r *schema.Resource, importID ImportID, attributes ...string) *schema.Resource {
	r.Identity = &schema.ResourceIdentity{
		Version: 0,
		SchemaFunc: func() map[string]*schema.Schema {
			identity := make(map[string]*schema.Schema, len(attributes))
			for _, attribute := range attributes {
				identity[attribute] = &schema.Schema{Type: schema.TypeString, RequiredForImport: true}
			}
			return identity
		},
	}

	if r.Importer != nil {
		importByID := r.Importer.StateContext
		r.Importer.StateContext = func(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
			if d.Id() != "" {
				return importByID(ctx, d, meta)
			}

			identity, err := d.Identity()
			if err != nil {
				return nil, errors.Wrap(err, "could not get resource identity")
			}

			values := make(map[string]string, len(attributes))
			for _, attribute := range attributes {
				value, _ := identity.Get(attribute).(string)
				if value == "" {
					return nil, errors.Errorf("identity attribute %q is required to import", attribute)
				}
				values[attribute] = value
			}

			id, err := importID(ctx, values, meta)
			if err != nil {
				return nil, err
			}
			d.SetId(id)

			return importByID(ctx, d, meta)
		}
	}

	return r
}

func SetIdentity(d *schema.ResourceData, attribute, value string) error {
	identity, err := d.Identity()
	if err != nil {
		return errors.Wrap(err, "could not get resource identity")
	}

	return errors.Wrapf(identity.Set(attribute, value), "could not set identity attribute %q", attribute)
}

// SetIdentityAttributes sets attributes that are part of the identity, in the
// state and in the identity.
func SetIdentityAttributes(d *schema.ResourceData, attributes map[string]string) error {
	for attribute, value := range attributes {
		if err := d.Set(attribute, value); err != nil {
			return errors.Wrapf(err, "could not set %s", attribute)
		}

		if err := SetIdentity(d, attribute, value); err != nil {
			return err
		}
	}

	return nil
}
