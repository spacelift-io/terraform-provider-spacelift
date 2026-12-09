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

func TestContextAttachmentResource(t *testing.T) {
	t.Parallel()

	t.Run("with a stack", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := func(priority int) string {
			return fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch     = "master"
					repository = "demo"
					name       = "Test stack %s"
				}

				resource "spacelift_context" "test" {
					name = "Test context %s"
				}

				resource "spacelift_context_attachment" "test" {
					context_id = spacelift_context.test.id
					stack_id   = spacelift_stack.test.id
					priority   = %d
				}
			`, randomID, randomID, priority)
		}

		const resourceName = "spacelift_context_attachment.test"

		testSteps(t, []resource.TestStep{
			{
				Config: config(1),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("stack_ulid")),
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("attachment_id")),
				},
				Check: Resource(
					resourceName,
					Attribute("stack_ulid", IsNotEmpty()),
					Attribute("id", IsNotEmpty()),
					Attribute("context_id", Contains(randomID)),
					AttributeNotPresent("module_id"),
					Attribute("stack_id", Contains(randomID)),
					Attribute("priority", Equals("1")),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateId:     fmt.Sprintf("test-context-%s/test-stack-%s", randomID, randomID),
				ImportStateVerify: true,
			},
			{
				ResourceName:    resourceName,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			},
			{
				Config: config(2),
				Check: Resource(
					resourceName,
					Attribute("priority", Equals("2")),
				),
			},
		})
	})

	t.Run("with a module", func(t *testing.T) {
		const resourceName = "spacelift_context_attachment.test"

		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`
				resource "spacelift_module" "test" {
                    name       = "test-module-%s"
					branch     = "master"
					repository = "terraform-bacon-tasty"
				}

				resource "spacelift_context" "test" {
					name = "Test context %s"
				}

				resource "spacelift_context_attachment" "test" {
					context_id = spacelift_context.test.id
					module_id  = spacelift_module.test.id
					priority   = 1
				}
			`, randomID, randomID),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectIdentityValueMatchesState("spacelift_context_attachment.test", tfjsonpath.New("stack_ulid")),
					statecheck.ExpectIdentityValueMatchesState("spacelift_context_attachment.test", tfjsonpath.New("attachment_id")),
				},
				Check: Resource(
					"spacelift_context_attachment.test",
					Attribute("stack_ulid", IsNotEmpty()),
					Attribute("id", IsNotEmpty()),
					Attribute("module_id", Equals(fmt.Sprintf("terraform-default-test-module-%s", randomID))),
					AttributeNotPresent("stack_id"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateId:     fmt.Sprintf("test-context-%s/terraform-default-test-module-%s", randomID, randomID),
				ImportStateVerify: true,
			},
			{
				ResourceName:    resourceName,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			}})
	})
}
