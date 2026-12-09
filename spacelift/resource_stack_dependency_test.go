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

func TestStackDependencyResource(t *testing.T) {
	t.Parallel()

	const resourceName = "spacelift_stack_dependency.test"

	t.Run("creates and updates stack dependency", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := func(triggerAlways string) string {
			return fmt.Sprintf(`
			resource "spacelift_stack" "test1" {
				branch     = "master"
				repository = "demo"
				name       = "my-first-stack-%s"
			}

			resource "spacelift_stack" "test2" {
				branch     = "master"
				repository = "demo"
				name       = "my-second-stack-%s"
			}

			resource "spacelift_stack_dependency" "test" {
				stack_id = spacelift_stack.test1.id
				depends_on_stack_id = spacelift_stack.test2.id
				%s
			}
		`, randomID, randomID, triggerAlways)
		}

		testStepsMux(t, []resource.TestStep{
			{
				Config: config(""),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("stack_ulid")),
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("dependency_id")),
				},
				Check: Resource(
					resourceName,
					Attribute("stack_ulid", IsNotEmpty()),
					Attribute("id", IsNotEmpty()),
					Attribute("stack_id", StartsWith("my-first-stack")),
					Attribute("depends_on_stack_id", StartsWith("my-second-stack")),
					Attribute("trigger_always", Equals("false")),
				),
			},
			{
				Config: config("trigger_always = true"),
				Check: Resource(
					resourceName,
					Attribute("trigger_always", Equals("true")),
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
				Config: config("trigger_always = false"),
				Check: Resource(
					resourceName,
					Attribute("trigger_always", Equals("false")),
				),
			},
		})
	})

	t.Run("imports stack dependency using human-readable format", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := func() string {
			return fmt.Sprintf(`
			resource "spacelift_stack" "test1" {
				branch     = "master"
				repository = "demo"
				name       = "my-first-stack-%s"
			}

			resource "spacelift_stack" "test2" {
				branch     = "master"
				repository = "demo"
				name       = "my-second-stack-%s"
			}

			resource "spacelift_stack_dependency" "test" {
				stack_id = spacelift_stack.test1.id
				depends_on_stack_id = spacelift_stack.test2.id
			}
		`, randomID, randomID)
		}

		testStepsMux(t, []resource.TestStep{
			{
				Config: config(),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateId:     fmt.Sprintf("my-first-stack-%s/my-second-stack-%s", randomID, randomID),
				ImportStateVerify: true,
			},
			{
				ResourceName:    resourceName,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			},
		})
	})
}
