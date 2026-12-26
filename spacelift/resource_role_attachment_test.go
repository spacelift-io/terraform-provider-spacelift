package spacelift

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	. "github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/testhelpers"
)

func TestRoleAttachmentResource(t *testing.T) {
	t.Parallel()

	const resourceName = "spacelift_role_attachment.test"

	t.Run("exactly one of API key, Flows project, IDP group mapping, stack, or user must be set", func(t *testing.T) {
		config := `
			resource "spacelift_role_attachment" "test" {
				api_key_id           = "AAAA"
				flows_project_id     = "GGGG"
				idp_group_mapping_id = "BBBB"
				stack_id             = "CCCC"
				user_id              = "DDDD"
				space_id             = "EEEE"
				role_id              = "FFFF"
			}
		`

		testSteps(t, []resource.TestStep{
			{
				Config:      config,
				ExpectError: regexp.MustCompile("(?s)only one of\\s+`api_key_id,flows_project_id,idp_group_mapping_id,stack_id,user_id`.*can be\\s+specified"),
			},
		})
	})

	t.Run("with an API key", func(t *testing.T) {
		apiKeyID := os.Getenv("SPACELIFT_API_KEY_ID")
		if apiKeyID == "" {
			t.Skip("SPACELIFT_API_KEY_ID environment variable is not set, skipping role attachment tests")
			return
		}

		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		configInitial := fmt.Sprintf(`
			resource "spacelift_role" "test" {
				name        = "Test role attachment - initial role %s"
				description = "Test role for attachment"
				actions     = ["SPACE_READ"]
			}

			resource "spacelift_space" "test" {
				name = "Test API Space %s"
				parent_space_id = "root"
			}

			resource "spacelift_role_attachment" "test" {
				api_key_id = "%s"
				role_id    = spacelift_role.test.id
				space_id   = spacelift_space.test.id
			}
		`, randomID, randomID, apiKeyID)

		configUpdated := fmt.Sprintf(`
		    resource "spacelift_role" "another_role" {
				name        = "Test role attachment - another role %s"
				description = "Another role for attachment"
				actions     = ["SPACE_READ", "SPACE_WRITE"]
			}

			resource "spacelift_space" "another_space" {
				name = "Test API Space Another %s"
				parent_space_id = "root"
			}

			resource "spacelift_role_attachment" "test" {
				api_key_id = "%s"
				role_id    = spacelift_role.another_role.id
				space_id   = spacelift_space.another_space.id
			}
		`, randomID, randomID, apiKeyID)

		testSteps(t, []resource.TestStep{
			{
				Config: configInitial,
				Check: Resource(
					resourceName,
					Attribute("id", IsNotEmpty()),
					Attribute("api_key_id", Equals(apiKeyID)),
					Attribute("role_id", IsNotEmpty()),
					Attribute("space_id", StartsWith("test-api-space-")),
					AttributeNotPresent("idp_group_mapping_id"),
				),
			},
			{
				Config: configUpdated,
				Check: Resource(
					resourceName,
					Attribute("id", IsNotEmpty()),
					Attribute("api_key_id", Equals(apiKeyID)),
					Attribute("role_id", IsNotEmpty()),
					Attribute("space_id", StartsWith("test-api-space-another-")),
					AttributeNotPresent("idp_group_mapping_id"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		})
	})

	t.Run("with a Flows project", func(t *testing.T) {
		// The backend stores the Flows project ID as an opaque string and does
		// not validate it against Flows, so no real project is needed.
		flowsProjectID := "0f8fad5b-d9cb-469f-a165-70867728950e"

		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		configInitial := fmt.Sprintf(`
			resource "spacelift_role" "test" {
				name        = "Test role attachment - initial role %s"
				description = "Test role for attachment"
				actions     = ["SPACE_READ"]
			}

			resource "spacelift_space" "test" {
				name = "Test Flows Space %s"
				parent_space_id = "root"
			}

			resource "spacelift_role_attachment" "test" {
				flows_project_id = "%s"
				role_id          = spacelift_role.test.id
				space_id         = spacelift_space.test.id
			}
		`, randomID, randomID, flowsProjectID)

		configUpdated := fmt.Sprintf(`
			resource "spacelift_role" "another_role" {
				name        = "Test role attachment - another role %s"
				description = "Another role for attachment"
				actions     = ["SPACE_READ", "SPACE_WRITE"]
			}

			resource "spacelift_space" "another_space" {
				name = "Test Flows Space Another %s"
				parent_space_id = "root"
			}

			resource "spacelift_role_attachment" "test" {
				flows_project_id = "%s"
				role_id          = spacelift_role.another_role.id
				space_id         = spacelift_space.another_space.id
			}
		`, randomID, randomID, flowsProjectID)

		testSteps(t, []resource.TestStep{
			{
				Config: configInitial,
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("FLOWS/")),
					Attribute("flows_project_id", Equals(flowsProjectID)),
					Attribute("role_id", IsNotEmpty()),
					Attribute("space_id", StartsWith("test-flows-space-")),
					AttributeNotPresent("api_key_id"),
					AttributeNotPresent("idp_group_mapping_id"),
					AttributeNotPresent("stack_id"),
					AttributeNotPresent("user_id"),
				),
			},
			{
				Config: configUpdated,
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("FLOWS/")),
					Attribute("flows_project_id", Equals(flowsProjectID)),
					Attribute("role_id", IsNotEmpty()),
					Attribute("space_id", StartsWith("test-flows-space-another-")),
					AttributeNotPresent("api_key_id"),
					AttributeNotPresent("idp_group_mapping_id"),
					AttributeNotPresent("stack_id"),
					AttributeNotPresent("user_id"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		})
	})

	t.Run("with an IDP group mapping", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		configInitial := fmt.Sprintf(`
			resource "spacelift_idp_group_mapping" "test" {
				name = "Test IDP Group Mapping %s"
	        }

			resource "spacelift_role" "test" {
				name        = "Test role attachment - initial role %s"
				description = "Test role for attachment"
				actions     = ["SPACE_READ"]
			}

			resource "spacelift_space" "test" {
				name = "Test IDP Space %s"
				parent_space_id = "root"
			}

			resource "spacelift_role_attachment" "test" {
				idp_group_mapping_id = spacelift_idp_group_mapping.test.id
				role_id              = spacelift_role.test.id
				space_id             = spacelift_space.test.id
			}
		`, randomID, randomID, randomID)

		configUpdated := fmt.Sprintf(`
			resource "spacelift_idp_group_mapping" "test" {
				name = "Test IDP Group Mapping %s Updated"
	        }
			
			resource "spacelift_role" "another_role" {
				name        = "Test role attachment - another role %s"
				description = "Another role for attachment"
				actions     = ["SPACE_READ", "SPACE_WRITE"]
			}

			resource "spacelift_space" "another_space" {
				name = "Test IDP Space Another %s"
				parent_space_id = "root"
			}

			resource "spacelift_role_attachment" "test" {
				idp_group_mapping_id = spacelift_idp_group_mapping.test.id
				role_id              = spacelift_role.another_role.id
				space_id             = spacelift_space.another_space.id
			}
		`, randomID, randomID, randomID)

		testSteps(t, []resource.TestStep{
			{
				Config: configInitial,
				Check: Resource(
					resourceName,
					Attribute("id", IsNotEmpty()),
					Attribute("idp_group_mapping_id", IsNotEmpty()),
					Attribute("role_id", IsNotEmpty()),
					Attribute("space_id", IsNotEmpty()),
				),
			},
			{
				Config: configUpdated,
				Check: Resource(
					resourceName,
					Attribute("id", IsNotEmpty()),
					Attribute("idp_group_mapping_id", IsNotEmpty()),
					Attribute("role_id", IsNotEmpty()),
					Attribute("space_id", IsNotEmpty()),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		})
	})

	t.Run("with a user", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		configInitial := fmt.Sprintf(`
			resource "spacelift_role" "test" {
				name        = "Test role attachment - initial role %s"
				description = "Test role for attachment"
				actions     = ["SPACE_READ"]
			}

			resource "spacelift_space" "test" {
				name = "Test User Space %s"
				parent_space_id = "root"
			}

			resource "spacelift_user" "test" {
				username = "%s"
				invitation_email = "%s"
			}

			resource "spacelift_role_attachment" "test" {
				user_id  = spacelift_user.test.id
				role_id  = spacelift_role.test.id
				space_id = spacelift_space.test.id
			}
		`, randomID, randomID, fmt.Sprintf("%s@example.com", randomID), fmt.Sprintf("%s@example.com", randomID))

		configUpdated := fmt.Sprintf(`
			resource "spacelift_role" "another_role" {
				name        = "Test role attachment - another role %s"
				description = "Another role for attachment"
				actions     = ["SPACE_READ", "SPACE_WRITE"]
			}

			resource "spacelift_space" "another_space" {
				name = "Test User Space Another %s"
				parent_space_id = "root"
			}

			resource "spacelift_user" "another_user" {
				username = "%s"
				invitation_email = "%s"
			}

			resource "spacelift_role_attachment" "test" {
				user_id  = spacelift_user.another_user.id
				role_id  = spacelift_role.another_role.id
				space_id = spacelift_space.another_space.id
			}
		`, randomID, randomID, fmt.Sprintf("%s+another@example.com", randomID), fmt.Sprintf("%s+another@example.com", randomID))

		testSteps(t, []resource.TestStep{
			{
				Config: configInitial,
				Check: Resource(
					resourceName,
					Attribute("id", IsNotEmpty()),
					Attribute("user_id", IsNotEmpty()),
					Attribute("role_id", IsNotEmpty()),
					Attribute("space_id", StartsWith("test-user-space-")),
					AttributeNotPresent("api_key_id"),
					AttributeNotPresent("idp_group_mapping_id"),
				),
			},
			{
				Config: configUpdated,
				Check: Resource(
					resourceName,
					Attribute("id", IsNotEmpty()),
					Attribute("user_id", IsNotEmpty()),
					Attribute("role_id", IsNotEmpty()),
					Attribute("space_id", StartsWith("test-user-space-another-")),
					AttributeNotPresent("api_key_id"),
					AttributeNotPresent("idp_group_mapping_id"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		})
	})

	t.Run("with a stack", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		configInitial := fmt.Sprintf(`
			resource "spacelift_stack" "test" {
				name        = "Test Stack %s"
				repository  = "demo"
				branch      = "master"
			}

			resource "spacelift_role" "test" {
				name        = "Test role attachment - initial role %s"
				description = "Test role for attachment"
				actions     = ["SPACE_READ"]
			}

			resource "spacelift_space" "test" {
				name = "Test Stack Space %s"
				parent_space_id = "root"
			}

			resource "spacelift_role_attachment" "test" {
				stack_id = spacelift_stack.test.id
				role_id  = spacelift_role.test.id
				space_id = spacelift_space.test.id
			}
		`, randomID, randomID, randomID)

		configUpdated := fmt.Sprintf(`
			resource "spacelift_stack" "test" {
				name        = "Test Stack %s"
				repository  = "demo"
				branch      = "master"
			}

			resource "spacelift_role" "another_role" {
				name        = "Test role attachment - another role %s"
				description = "Another role for attachment"
				actions     = ["SPACE_READ", "SPACE_WRITE"]
			}

			resource "spacelift_space" "another_space" {
				name = "Test Stack Space Another %s"
				parent_space_id = "root"
			}

			resource "spacelift_role_attachment" "test" {
				stack_id = spacelift_stack.test.id
				role_id  = spacelift_role.another_role.id
				space_id = spacelift_space.another_space.id
			}
		`, randomID, randomID, randomID)

		testSteps(t, []resource.TestStep{
			{
				Config: configInitial,
				Check: Resource(
					resourceName,
					Attribute("id", IsNotEmpty()),
					Attribute("stack_id", StartsWith("test-stack-")),
					Attribute("role_id", IsNotEmpty()),
					Attribute("space_id", StartsWith("test-stack-space-")),
					AttributeNotPresent("api_key_id"),
					AttributeNotPresent("idp_group_mapping_id"),
					AttributeNotPresent("user_id"),
				),
			},
			{
				Config: configUpdated,
				Check: Resource(
					resourceName,
					Attribute("id", IsNotEmpty()),
					Attribute("stack_id", StartsWith("test-stack-")),
					Attribute("role_id", IsNotEmpty()),
					Attribute("space_id", StartsWith("test-stack-space-another-")),
					AttributeNotPresent("api_key_id"),
					AttributeNotPresent("idp_group_mapping_id"),
					AttributeNotPresent("user_id"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		})
	})

	t.Run("stack role attachment with invalid stack ID", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := fmt.Sprintf(`
			resource "spacelift_role" "test" {
				name        = "Test role attachment %s"
				description = "Test role for attachment"
				actions     = ["SPACE_READ"]
			}

			resource "spacelift_space" "test" {
				name = "Test Space %s"
				parent_space_id = "root"
			}

			resource "spacelift_role_attachment" "test" {
				stack_id = "non-existent-stack"
				role_id  = spacelift_role.test.id
				space_id = spacelift_space.test.id
			}
		`, randomID, randomID)

		testSteps(t, []resource.TestStep{
			{
				Config:      config,
				ExpectError: regexp.MustCompile("could not create stack role binding|stack.*not found|not found"),
			},
		})
	})

	t.Run("empty required fields validation", func(t *testing.T) {
		config := `
			resource "spacelift_role_attachment" "test" {
				stack_id = "some-stack"
				role_id  = ""
				space_id = "some-space"
			}
		`

		testSteps(t, []resource.TestStep{
			{
				Config:      config,
				ExpectError: regexp.MustCompile("must not be an empty string"),
			},
		})
	})

	t.Run("empty space_id validation", func(t *testing.T) {
		config := `
			resource "spacelift_role_attachment" "test" {
				stack_id = "some-stack"
				role_id  = "some-role"
				space_id = ""
			}
		`

		testSteps(t, []resource.TestStep{
			{
				Config:      config,
				ExpectError: regexp.MustCompile("must not be an empty string"),
			},
		})
	})

	t.Run("stack import with invalid format", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				Config: `
					resource "spacelift_role_attachment" "test" {
						stack_id = "dummy-stack"
						role_id  = "dummy-role"
						space_id = "dummy-space"
					}
				`,
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateId:     "INVALID/some-id", // Should be STACK/some-id
				ImportStateVerify: false,
				ExpectError:       regexp.MustCompile("invalid import ID prefix"),
			},
		})
	})
}

func TestRoleAttachmentImport(t *testing.T) {
	t.Parallel()

	res := resourceRoleAttachment()

	validIDs := []string{
		"API/01F8Z5K4Y3D1G2H3J4K5L6M7N8",
		"FLOWS/01F8Z5K4Y3D1G2H3J4K5L6M7N8",
		"IDP/01F8Z5K4Y3D1G2H3J4K5L6M7N8",
		"STACK/01F8Z5K4Y3D1G2H3J4K5L6M7N8",
		"USER/01F8Z5K4Y3D1G2H3J4K5L6M7N8",
	}

	for _, id := range validIDs {
		t.Run("valid_"+id, func(t *testing.T) {
			d := res.TestResourceData()
			d.SetId(id)

			got, err := res.Importer.StateContext(context.Background(), d, nil)
			if err != nil {
				t.Fatalf("unexpected error for valid import ID %q: %v", id, err)
			}
			if len(got) != 1 || got[0].Id() != id {
				t.Fatalf("expected [%q], got %v", id, got)
			}
		})
	}

	invalidCases := []struct {
		name string
		id   string
	}{
		{name: "stack_slug_as_prefix", id: "my-stack-slug/01F8Z5K4Y3D1G2H3J4K5L6M7N8"},
		{name: "lowercase_prefix", id: "stack/01F8Z5K4Y3D1G2H3J4K5L6M7N8"},
		{name: "missing_prefix", id: "01F8Z5K4Y3D1G2H3J4K5L6M7N8"},
		{name: "empty_attachment_id", id: "STACK/"},
		{name: "extra_slash", id: "STACK/my-stack-slug/01F8Z5K4Y3D1G2H3J4K5L6M7N8"},
		{name: "empty_id", id: ""},
	}

	for _, tc := range invalidCases {
		t.Run("invalid_"+tc.name, func(t *testing.T) {
			d := res.TestResourceData()
			d.SetId(tc.id)

			_, err := res.Importer.StateContext(context.Background(), d, nil)
			if err == nil {
				t.Fatalf("expected error for invalid import ID %q, got nil", tc.id)
			}
			for _, prefix := range []string{"API", "FLOWS", "IDP", "STACK", "USER"} {
				if !strings.Contains(err.Error(), prefix) {
					t.Errorf("expected error %q to mention literal prefix %q", err.Error(), prefix)
				}
			}
		})
	}
}
