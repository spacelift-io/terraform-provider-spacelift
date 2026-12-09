package spacelift

import (
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs/vcs"
	. "github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/testhelpers"
)

const useGitCheckout = true

func TestGitLabIntegrationResource(t *testing.T) {
	t.Parallel()

	const resourceName = "spacelift_gitlab_integration.test"

	t.Run("creates and updates a GitLab integration without an error", func(t *testing.T) {
		random := func() string { return acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum) }

		var (
			name   = "my-test-gitlab-integration-" + random()
			host   = "https://gitlab.com/" + random()
			token  = "access-" + random()
			descr  = "description " + random()
			labels = `["label1", "label2"]`
		)

		configGitLab := func(host, token, descr, labels, vcsChecks string, useGitCheckout bool) string {
			return `
				resource "spacelift_gitlab_integration" "test" {
					name              = "` + name + `"
					api_host          = "` + host + `"
					user_facing_host  = "` + host + `"
					private_token     = "` + token + `"
					description       = "` + descr + `"
					labels            = ` + labels + `
					vcs_checks       = ` + vcsChecks + `
					use_git_checkout = ` + strconv.FormatBool(useGitCheckout) + `
				}
			`
		}

		configStack := func() string {
			return `
				resource "spacelift_worker_pool" "test" {
					name      = "Let's create a dummy worker pool to avoid running the job ` + name + `"
					space_id  = "` + testConfig.SourceCode.Gitlab.SpaceLevel.Space + `"
				}

				resource "spacelift_stack" "test" {
					name            = "stack-for-` + name + `"
					repository      = "` + testConfig.SourceCode.Gitlab.Repository.Name + `"
					branch          = "` + testConfig.SourceCode.Gitlab.Repository.Branch + `"
					space_id        = "` + testConfig.SourceCode.Gitlab.SpaceLevel.Space + `"
					worker_pool_id  = spacelift_worker_pool.test.id
					gitlab {
						namespace = "` + testConfig.SourceCode.Gitlab.Repository.Namespace + `"
						id = spacelift_gitlab_integration.test.id
					}
				}
			`
		}

		configRun := func() string {
			return `
				resource "spacelift_run" "test" {
					stack_id = spacelift_stack.test.id
					keepers = { "branch" = "` + testConfig.SourceCode.Gitlab.Repository.Branch + `" }
				}
			`
		}

		spaceLevel := testConfig.SourceCode.Gitlab.SpaceLevel

		testSteps(t, []resource.TestStep{
			{
				Config: configGitLab(host, token, descr, "null", "null", !useGitCheckout),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("ulid")),
				},
				Check: Resource(
					resourceName,
					Attribute("ulid", IsNotEmpty()),
					Attribute(gitLabName, Equals(name)),
					Attribute(gitLabAPIHost, Equals(host)),
					Attribute(gitLabUserFacingHost, Equals(host)),
					Attribute(gitLabToken, Equals(token)),
					Attribute(gitLabWebhookURL, IsNotEmpty()),
					Attribute(gitLabWebhookSecret, IsNotEmpty()),
					Attribute(gitLabIsDefault, Equals("false")),
					Attribute(gitLabDescription, Equals(descr)),
					AttributeNotPresent(gitLabLabels),
					Attribute(gitLabVCSChecks, Equals(vcs.CheckTypeDefault)),
					Attribute(gitLabUseGitCheckout, Equals("false")),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{gitLabToken}, // specified only in the config
			},
			{
				ResourceName:    resourceName,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
				// private_token is never read back, so the import plans an update.
				ExpectNonEmptyPlan: true,
			},
			{
				Config: configGitLab(host, token, "new descr", `["new label1"]`, "null", !useGitCheckout),
				Check: Resource(
					resourceName,
					Attribute(gitLabAPIHost, Equals(host)),
					Attribute(gitLabUserFacingHost, Equals(host)),
					Attribute(gitLabIsDefault, Equals("false")),
					Attribute(gitLabDescription, Equals("new descr")),
					Attribute(gitLabLabels+".#", Equals("1")),
					Attribute(gitLabLabels+".0", Equals("new label1")),
					Attribute(gitLabVCSChecks, Equals(vcs.CheckTypeDefault)),
					Attribute(gitLabUseGitCheckout, Equals("false")),
				),
			},
			{
				Config: configGitLab(spaceLevel.APIHost, spaceLevel.Token, descr, labels, "null", useGitCheckout),
				Check: Resource(
					resourceName,
					Attribute(gitLabAPIHost, Equals(spaceLevel.APIHost)),
					Attribute(gitLabUserFacingHost, Equals(spaceLevel.APIHost)),
					Attribute(gitLabIsDefault, Equals("false")),
					Attribute(gitLabToken, Equals(spaceLevel.Token)),
					Attribute(gitLabDescription, Equals(descr)),
					Attribute(gitLabLabels+".#", Equals("2")),
					Attribute(gitLabLabels+".0", Equals("label1")),
					Attribute(gitLabLabels+".1", Equals("label2")),
					Attribute(gitLabVCSChecks, Equals(vcs.CheckTypeDefault)),
					Attribute(gitLabUseGitCheckout, Equals("true")),
				),
			},
			{
				Config: configGitLab(spaceLevel.APIHost, spaceLevel.Token, descr, labels, "null", !useGitCheckout) + configStack(),
				Check: Resource(
					"spacelift_stack.test",
					Attribute("gitlab.0.id", Equals(name)),
				),
			},
			{
				Config: configGitLab(spaceLevel.APIHost, spaceLevel.Token, descr, labels, "null", useGitCheckout) + configStack() + configRun(),
				Check: Resource(
					"spacelift_run.test",
					Attribute(gitLabID, IsNotEmpty()),
					Attribute("stack_id", Equals("stack-for-"+name)),
				),
			},
			{
				Config: configGitLab(spaceLevel.APIHost, spaceLevel.Token, descr, labels, `"`+vcs.CheckTypeAggregated+`"`, useGitCheckout),
				Check: Resource(
					resourceName,
					Attribute(gitLabVCSChecks, Equals(vcs.CheckTypeAggregated)),
				),
			},
			{
				Config: configGitLab(spaceLevel.APIHost, spaceLevel.Token, descr, labels, `"`+vcs.CheckTypeAll+`"`, useGitCheckout),
				Check: Resource(
					resourceName,
					Attribute(gitLabVCSChecks, Equals(vcs.CheckTypeAll)),
				),
			},
			{
				Config: configGitLab(spaceLevel.APIHost, spaceLevel.Token, descr, labels, `"`+vcs.CheckTypeIndividual+`"`, useGitCheckout),
				Check: Resource(
					resourceName,
					Attribute(gitLabVCSChecks, Equals(vcs.CheckTypeIndividual)),
				),
			},
		})
	})

	t.Run("creates and updates a GitLab integration with write-only fields and without an error", func(t *testing.T) {
		random := func() string { return acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum) }

		var (
			name  = "my-test-gitlab-integration-" + random()
			host  = "https://gitlab.com/" + random()
			token = "access-" + random()
			descr = "description " + random()
		)

		configGitLab := func(host, token, tokenVersion, descr, labels, vcsChecks string, useGitCheckout bool) string {
			return `
				resource "spacelift_gitlab_integration" "test" {
					name                     = "` + name + `"
					api_host                 = "` + host + `"
					user_facing_host         = "` + host + `"
					private_token_wo         = "` + token + `"
					private_token_wo_version = "` + tokenVersion + `"
					description              = "` + descr + `"
					labels                   = ` + labels + `
					vcs_checks               = ` + vcsChecks + `
					use_git_checkout         = ` + strconv.FormatBool(useGitCheckout) + `
				}
			`
		}

		testSteps(t, []resource.TestStep{
			{
				Config: configGitLab(host, token, "1", descr, "null", "null", !useGitCheckout),
				Check: Resource(
					resourceName,
					Attribute(gitLabName, Equals(name)),
					Attribute(gitLabAPIHost, Equals(host)),
					Attribute(gitLabUserFacingHost, Equals(host)),
					Attribute(gitLabWebhookURL, IsNotEmpty()),
					Attribute(gitLabWebhookSecret, IsNotEmpty()),
					Attribute(gitLabIsDefault, Equals("false")),
					Attribute(gitLabDescription, Equals(descr)),
					AttributeNotPresent(gitLabLabels),
					Attribute(gitLabVCSChecks, Equals(vcs.CheckTypeDefault)),
					Attribute(gitLabUseGitCheckout, Equals("false")),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{gitLabToken, gitLabTokenWoVersion}, // specified only in the config
			},
			{
				Config: configGitLab(host, token, "1", "new descr", `["new label1"]`, "null", !useGitCheckout),
				Check: Resource(
					resourceName,
					Attribute(gitLabAPIHost, Equals(host)),
					Attribute(gitLabUserFacingHost, Equals(host)),
					Attribute(gitLabIsDefault, Equals("false")),
					Attribute(gitLabDescription, Equals("new descr")),
					Attribute(gitLabLabels+".#", Equals("1")),
					Attribute(gitLabLabels+".0", Equals("new label1")),
					Attribute(gitLabVCSChecks, Equals(vcs.CheckTypeDefault)),
					Attribute(gitLabUseGitCheckout, Equals("false")),
				),
			},
			{
				// Rotating the token only bumps private_token_wo_version. That must update the
				// integration in place: a replacement would cut over every stack that uses it.
				Config: configGitLab(host, "rotated-"+token, "2", "new descr", `["new label1"]`, "null", !useGitCheckout),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
		})
	})
}

func TestGitLabIntegrationClearLabels(t *testing.T) {
	t.Parallel()

	const resourceName = "spacelift_gitlab_integration.test"

	t.Run("creates and updates a GitLab integration without an error", func(t *testing.T) {
		random := func() string { return acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum) }

		var (
			name  = "my-test-gitlab-integration-" + random()
			host  = "https://gitlab.com/" + random()
			token = "access-" + random()
			descr = "description " + random()
		)

		configGitLab := func(host, token, descr, labels string) string {
			return `
				resource "spacelift_gitlab_integration" "test" {
					name              = "` + name + `"
					api_host          = "` + host + `"
					user_facing_host  = "` + host + `"
					private_token     = "` + token + `"
					description       = "` + descr + `"
					labels            = ` + labels + `
				}
			`
		}
		testSteps(t, []resource.TestStep{
			{
				Config: configGitLab(host, token, descr, "null"),
				Check: Resource(
					resourceName,
					AttributeNotPresent(gitLabLabels),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{gitLabToken}, // specified only in the config
			},
			{
				Config: configGitLab(host, token, "new descr", `["new label1"]`),
				Check: Resource(
					resourceName,
					Attribute(gitLabLabels+".#", Equals("1")),
					Attribute(gitLabLabels+".0", Equals("new label1")),
				),
			},
			{
				Config: configGitLab(host, host, descr, "null"),
				Check: Resource(
					resourceName,
					AttributeNotPresent(gitLabLabels),
				),
			},
		})
	})
}
