package spacelift

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	. "github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/testhelpers"
)

func TestEnvironmentVariableResource(t *testing.T) {
	t.Parallel()

	const resourceName = "spacelift_environment_variable.test"

	t.Run("with a context", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := func(writeOnly bool, description string) string {
			return fmt.Sprintf(`
				resource "spacelift_context" "test" {
					name = "My first context %s"
				}

				resource "spacelift_environment_variable" "test" {
					context_id  = spacelift_context.test.id
					name        = "BACON"
					value       = "is tasty"
					write_only  = %t
					description = %s
				}
			`, randomID, writeOnly, description)
		}

		const resourceName = "spacelift_environment_variable.test"

		testSteps(t, []resource.TestStep{
			{
				Config: config(true, `"Bacon is tasty"`),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("parent_ulid")),
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("name")),
				},
				Check: Resource(
					resourceName,
					Attribute("parent_ulid", IsNotEmpty()),
					Attribute("id", IsNotEmpty()),
					Attribute("checksum", Equals("4d5d01ea427b10dd483e8fce5b5149fb5a9814e9ee614176b756ca4a65c8f154")),
					Attribute("context_id", Contains(randomID)),
					Attribute("name", Equals("BACON")),
					Attribute("value", Equals("4d5d01ea427b10dd483e8fce5b5149fb5a9814e9ee614176b756ca4a65c8f154")),
					Attribute("write_only", Equals("true")),
					Attribute("description", Equals("Bacon is tasty")),
					AttributeNotPresent("module_id"),
					AttributeNotPresent("stack_id"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:    resourceName,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			},
			{
				Config: config(false, "null"),
				Check: Resource(
					resourceName,
					Attribute("value", Equals("is tasty")),
					Attribute("write_only", Equals("false")),
					Attribute("description", IsEmpty()),
				),
			},
		})
	})

	t.Run("with a module", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`
				resource "spacelift_module" "test" {
                    name           = "test-module-%s"
					branch         = "master"
					repository     = "terraform-bacon-tasty"
				}
	
				resource "spacelift_environment_variable" "test" {
					module_id  = spacelift_module.test.id
					name       = "BACON"
					value      = "is tasty"
					description = "Bacon is tasty"
				}
			`, randomID),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("parent_ulid")),
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("name")),
				},
				Check: Resource(
					resourceName,
					Attribute("parent_ulid", IsNotEmpty()),
					Attribute("module_id", Equals(fmt.Sprintf("terraform-default-test-module-%s", randomID))),
					Attribute("value", Equals("4d5d01ea427b10dd483e8fce5b5149fb5a9814e9ee614176b756ca4a65c8f154")),
					Attribute("write_only", Equals("true")),
					Attribute("description", Equals("Bacon is tasty")),
					AttributeNotPresent("context_id"),
					AttributeNotPresent("stack_id"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:    resourceName,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			},
		})
	})

	t.Run("with a stack", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch     = "master"
					repository = "demo"
					name       = "Test stack %s"
				}
	
				resource "spacelift_environment_variable" "test" {
					stack_id    = spacelift_stack.test.id
					value       = "is tasty"
					name        = "BACON"
					description = "Bacon is tasty"
				}
			`, randomID),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("parent_ulid")),
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("name")),
				},
				Check: Resource(
					resourceName,
					Attribute("parent_ulid", IsNotEmpty()),
					Attribute("stack_id", StartsWith("test-stack-")),
					Attribute("stack_id", Contains(randomID)),
					Attribute("value", Equals("4d5d01ea427b10dd483e8fce5b5149fb5a9814e9ee614176b756ca4a65c8f154")),
					Attribute("description", Equals("Bacon is tasty")),
					AttributeNotPresent("context_id"),
					AttributeNotPresent("module_id"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:    resourceName,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			},
		})
	})

	t.Run("with a context and write-only value", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := func(value string, version int) string {
			return fmt.Sprintf(`
				resource "spacelift_context" "test" {
					name = "My first context %s"
				}

				resource "spacelift_environment_variable" "test" {
					context_id       = spacelift_context.test.id
					name             = "BACON"
					value_wo         = "%s"
					value_wo_version = %d
				}
			`, randomID, value, version)
		}

		testSteps(t, []resource.TestStep{
			{
				Config: config("is tasty", 1),
				Check: Resource(
					resourceName,
					Attribute("id", IsNotEmpty()),
					Attribute("checksum", Equals("4d5d01ea427b10dd483e8fce5b5149fb5a9814e9ee614176b756ca4a65c8f154")),
					Attribute("context_id", Contains(randomID)),
					Attribute("name", Equals("BACON")),
					Attribute("write_only", Equals("true")),
					AttributeNotPresent("module_id"),
					AttributeNotPresent("stack_id"),
				),
			},
			{
				Config: config("is very tasty", 2),
				Check: Resource(
					resourceName,
					Attribute("checksum", Equals("475d4301211860d23b1cda67186545da62e8219e7835f303f94dd59ab2d11539")),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value", "value_wo_version"},
			},
			{
				ResourceName:       resourceName,
				ImportState:        true,
				ImportStateKind:    resource.ImportBlockWithResourceIdentity,
				ExpectNonEmptyPlan: true,
			},
		})
	})
}
