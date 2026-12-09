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

func TestNamedWebhookResource(t *testing.T) {
	t.Parallel()

	const resourceName = "spacelift_named_webhook.test"

	t.Run("attach a webhook to root space with all fields filled", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := func(endpoint string) string {
			return fmt.Sprintf(`
				resource "spacelift_named_webhook" "test" {
					endpoint         = "%s"
					space_id         = "root"
					name             = "testing-named-%s"
					labels           = ["1", "2"]
					secret           = "super-secret"
					enabled          = true
					retry_on_failure = false
				}
			`, endpoint, randomID)
		}

		testSteps(t, []resource.TestStep{
			{
				Config: config("https://bacon.net"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("ulid")),
				},
				Check: Resource(
					resourceName,
					Attribute("ulid", IsNotEmpty()),
					Attribute("id", IsNotEmpty()),
					Attribute("endpoint", Equals("https://bacon.net")),
					Attribute("secret", Equals("")),
					Attribute("space_id", Equals("root")),
					Attribute("name", Equals(fmt.Sprintf("testing-named-%s", randomID))),
					Attribute("enabled", Equals("true")),
					SetEquals("labels", "1", "2"),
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
				Config: config("https://cabbage.org"),
				Check:  Resource(resourceName, Attribute("endpoint", Equals("https://cabbage.org"))),
			},
		})
	})

	t.Run("attach a webhook to root space with default values", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := func(endpoint string) string {
			return fmt.Sprintf(`
				resource "spacelift_named_webhook" "test" {
					endpoint         = "%s"
					space_id         = "root"
					name             = "testing-named-%s"
					enabled          = true
					retry_on_failure = false
				}
			`, endpoint, randomID)
		}

		testSteps(t, []resource.TestStep{
			{
				Config: config("https://bacon.net"),
				Check: Resource(
					resourceName,
					Attribute("id", IsNotEmpty()),
					Attribute("endpoint", Equals("https://bacon.net")),
					Attribute("secret", Equals("")),
					Attribute("space_id", Equals("root")),
					Attribute("name", Equals(fmt.Sprintf("testing-named-%s", randomID))),
					Attribute("enabled", Equals("true")),
					AttributeNotPresent("labels"),
				),
			},
		})
	})

	t.Run("attach a webhook to root space with write-only values", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := func(endpoint string) string {
			return fmt.Sprintf(`
				resource "spacelift_named_webhook" "test" {
					endpoint          = "%s"
					space_id          = "root"
					name              = "testing-named-%s"
					enabled           = true
					secret_wo         = "super-secret"
					secret_wo_version = 1
					retry_on_failure  = false
				}
			`, endpoint, randomID)
		}

		testSteps(t, []resource.TestStep{
			{
				Config: config("https://bacon.net"),
				Check: Resource(
					resourceName,
					Attribute("id", IsNotEmpty()),
					Attribute("endpoint", Equals("https://bacon.net")),
					Attribute("space_id", Equals("root")),
					Attribute("name", Equals(fmt.Sprintf("testing-named-%s", randomID))),
					Attribute("enabled", Equals("true")),
					AttributeNotPresent("labels"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"secret", "secret_wo_version"},
			},
		})
	})
}
