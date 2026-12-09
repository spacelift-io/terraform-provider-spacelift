package spacelift

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	. "github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/testhelpers"
)

func TestDriftDetectionResource(t *testing.T) {
	t.Parallel()

	const resourceName = "spacelift_drift_detection.test"

	t.Run("with a stack", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := func(reconcile, ignoreState bool, schedule []string) string {
			scheduleStrs := make([]string, len(schedule))
			for i := range schedule {
				scheduleStrs[i] = `"` + schedule[i] + `"`
			}

			return fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch     = "master"
					repository = "demo"
					name       = "Test stack %s"
				}

				resource "spacelift_drift_detection" "test" {
					stack_id     = spacelift_stack.test.id
					reconcile    = %t
					ignore_state = %t
					schedule     = [%s]
				}
			`, randomID, reconcile, ignoreState, strings.Join(scheduleStrs, ", "))
		}

		testSteps(t, []resource.TestStep{
			{
				Config: config(true, true, []string{"*/3 * * * *", "*/4 * * * *"}),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("stack_ulid")),
				},
				Check: Resource(
					resourceName,
					Attribute("stack_ulid", IsNotEmpty()),
					Attribute("id", IsNotEmpty()),
					Attribute("stack_id", Contains(randomID)),
					Attribute("reconcile", Equals("true")),
					Attribute("ignore_state", Equals("true")),
					Attribute("timezone", Equals("UTC")),
					Attribute("schedule.#", Equals("2")),
					Attribute("schedule.0", Equals("*/3 * * * *")),
					Attribute("schedule.1", Equals("*/4 * * * *")),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateId:     fmt.Sprintf("stack/test-stack-%s", randomID),
				ImportStateVerify: true,
			},
			{
				ResourceName:    resourceName,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			},
			{
				Config: config(false, false, []string{"*/5 * * * *"}),
				Check: Resource(
					resourceName,
					Attribute("reconcile", Equals("false")),
					Attribute("ignore_state", Equals("false")),
					Attribute("schedule.#", Equals("1")),
					Attribute("schedule.0", Equals("*/5 * * * *")),
				),
			},
		})
	})
}

func TestReadDistinguishesMissingStackFromMissingIntegration(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "stack not found",
			body: `{"data":{"stack":null}}`,
			want: "stack not found",
		},
		{
			name: "integration not found",
			body: `{"data":{"stack":{"ulid":"U1","integrations":null}}}`,
			want: "drift detection integration not found",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(server.Close)

			driftDetection, missing, err := stackDriftDetection(context.Background(), "stack-id", internal.NewClient(server.URL, "token", nil, nil))
			if err != nil || driftDetection != nil {
				t.Fatalf("got %+v, %v, want nothing", driftDetection, err)
			}
			if missing != tc.want {
				t.Fatalf("got %q, want %q", missing, tc.want)
			}
		})
	}
}
