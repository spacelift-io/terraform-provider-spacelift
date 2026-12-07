package spacelift

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/shurcooL/graphql"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

func toBool(input any) graphql.Boolean {
	return graphql.Boolean(input.(bool))
}

func toOptionalBool(input any) *graphql.Boolean {
	v := toBool(input)
	return &v
}

func toID(input any) graphql.ID {
	return graphql.ID(input)
}

// toOptionalID returns nil for an empty string, so that the argument is sent as
// a null ID rather than an empty one.
func toOptionalID(input any) *graphql.ID {
	s, ok := input.(string)
	if !ok || s == "" {
		return nil
	}

	v := graphql.ID(s)
	return &v
}

func toOptionalString(input any) *graphql.String {
	v := toString(input)
	return &v
}

func toString(input any) graphql.String {
	return graphql.String(input.(string))
}

func toMap(input any) map[string]any {
	return input.(map[string]any)
}

func toOptionalInt(input any) *graphql.Int {
	v := graphql.Int(input.(int)) //nolint:gosec // safe: value known to fit in int32
	return &v
}

func listToStringList(input any) []graphql.String {
	if input == nil {
		return nil
	}

	v := input.([]any)
	var arr []graphql.String
	if len(v) > 0 {
		for _, expr := range v {
			arr = append(arr, toString(expr))
		}
	}
	return arr
}

func listToOptionalStringList(input any) *[]graphql.String {
	if input == nil {
		return nil
	}

	l := listToStringList(input)
	if l == nil {
		// An explicitly empty list: return a pointer to an empty slice so
		// the field is sent as [] instead of being omitted from the GraphQL
		// input (omitempty only omits a nil pointer). Callers that must
		// distinguish an omitted list from an explicitly empty one (the
		// runtime_config hooks) make that distinction before calling this.
		empty := []graphql.String{}
		return &empty
	}
	return &l
}

func setToOptionalStringList(input any) *[]graphql.String {
	if input == nil {
		return nil
	}

	if labelSet, ok := input.(*schema.Set); ok {
		var labels []graphql.String
		for _, label := range labelSet.List() {
			labels = append(labels, toString(label))
		}
		return &labels
	}

	return nil
}

func toOptionalStringMap(input any) *structs.StringMap {
	var customHeaders structs.StringMap
	for k, v := range toMap(input) {
		customHeaders.Entries = append(customHeaders.Entries, structs.KeyValuePair{
			Key:   k,
			Value: v.(string),
		})
	}
	if len(customHeaders.Entries) == 0 {
		return nil
	}
	return &customHeaders
}

// getOptionalBool checks if user has explicitly set a boolean value in the configuration and returns it as a pointer to graphql.Boolean.
// If the value is not set in the configuration, it returns nil.
func getOptionalBool(d *schema.ResourceData, key string) *graphql.Boolean {
	// Check if the raw config has the key set explicitly
	rawConfig := d.GetRawConfig()

	if rawConfig.IsNull() {
		return nil
	}

	configValue := rawConfig.GetAttr(key)
	if configValue.IsNull() {
		return nil
	}

	// User explicitly set the value in config
	return toOptionalBool(d.Get(key))
}

// For a Computed attribute, d.Get returns the value from state when the config
// omits the key. Sending that value back would stop the backend from applying its
// version-based default on create. The nil makes the backend use that default on
// create and keep the stored value on update. getOptionalBool reads only
// top-level keys, so a key inside a single-item block needs this variant.
func getOptionalBlockBool(d *schema.ResourceData, block, key string) *graphql.Boolean {
	rawConfig := d.GetRawConfig()
	if rawConfig.IsNull() {
		return nil
	}

	rawBlock := rawConfig.GetAttr(block)
	if rawBlock.IsNull() || !rawBlock.IsKnown() || rawBlock.LengthInt() == 0 {
		return nil
	}

	configValue := rawBlock.AsValueSlice()[0].GetAttr(key)
	if configValue.IsNull() {
		return nil
	}

	return toOptionalBool(d.Get(block + ".0." + key))
}

// convertToString converts various types to their string representation
// This is used for plugin parameters where the API expects strings but users provide typed values
func convertToString(input any) string {
	if input == nil {
		return ""
	}

	switch v := input.(type) {
	case string:
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	case int, int32, int64, float32, float64:
		return fmt.Sprintf("%v", v)
	default:
		// Fallback to fmt.Sprintf for any other type
		return fmt.Sprintf("%v", v)
	}
}
