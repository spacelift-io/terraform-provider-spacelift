package spacelift

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	tftest "github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
	. "github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/testhelpers"
)

func TestStackResource(t *testing.T) {
	t.Parallel()

	const resourceName = "spacelift_stack.test"

	t.Run("with GitHub and no state import", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := func(description string, protectFromDeletion, enableWellKnownSecretMasking, preventChangesWhenLocked bool) string {
			return fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					after_apply              = ["ls -la", "rm -rf /"]
					after_destroy            = ["echo 'after_destroy'"]
					after_init               = ["terraform fmt -check", "tflint"]
					after_perform            = ["echo 'after_perform'"]
					after_plan               = ["echo 'after_plan'"]
					after_run                = ["echo 'after_run'"]
					autodeploy               = true
					autoretry                = false
					before_apply             = ["ls -la", "rm -rf /"]
					before_destroy           = ["echo 'before_destroy'"]
					before_init              = ["terraform fmt -check", "tflint"]
					before_perform           = ["echo 'before_perform'"]
					before_plan              = ["echo 'before_plan'"]
					branch                   = "master"
					description              = "%s"
					import_state             = "{}"
					labels                   = ["one", "two"]
					name                     = "Provider test stack %s"
					project_root             = "root"
					additional_project_globs = ["/bacon", "/bacon/eggs/*"]
					git_sparse_checkout_paths = ["root", "root/eggs", "becon"]
					protect_from_deletion    = %t
					prevent_changes_when_locked = %t
					repository               = "demo"
					runner_image             = "custom_image:runner"
					enable_well_known_secret_masking = %t
				}
			`, description, randomID, protectFromDeletion, preventChangesWhenLocked, enableWellKnownSecretMasking)
		}

		const resourceName = "spacelift_stack.test"

		testSteps(t, []resource.TestStep{
			{
				Config: config("old description", true, false, false),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("ulid")),
				},
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack-")),
					Attribute("ulid", IsNotEmpty()),
					Attribute("after_apply.#", Equals("2")),
					Attribute("after_apply.0", Equals("ls -la")),
					Attribute("after_apply.1", Equals("rm -rf /")),
					Attribute("after_destroy.#", Equals("1")),
					Attribute("after_destroy.0", Equals("echo 'after_destroy'")),
					Attribute("after_init.#", Equals("2")),
					Attribute("after_init.0", Equals("terraform fmt -check")),
					Attribute("after_init.1", Equals("tflint")),
					Attribute("after_perform.#", Equals("1")),
					Attribute("after_perform.0", Equals("echo 'after_perform'")),
					Attribute("after_plan.#", Equals("1")),
					Attribute("after_plan.0", Equals("echo 'after_plan'")),
					Attribute("after_run.#", Equals("1")),
					Attribute("after_run.0", Equals("echo 'after_run'")),
					Attribute("autodeploy", Equals("true")),
					Attribute("autoretry", Equals("false")),
					Attribute("before_apply.#", Equals("2")),
					Attribute("before_apply.0", Equals("ls -la")),
					Attribute("before_apply.1", Equals("rm -rf /")),
					Attribute("before_destroy.#", Equals("1")),
					Attribute("before_destroy.0", Equals("echo 'before_destroy'")),
					Attribute("before_init.#", Equals("2")),
					Attribute("before_init.0", Equals("terraform fmt -check")),
					Attribute("before_init.1", Equals("tflint")),
					Attribute("before_perform.#", Equals("1")),
					Attribute("before_perform.0", Equals("echo 'before_perform'")),
					Attribute("before_plan.#", Equals("1")),
					Attribute("before_plan.0", Equals("echo 'before_plan'")),
					Attribute("branch", Equals("master")),
					Attribute("description", Equals("old description")),
					Attribute("github_action_deploy", Equals("true")),
					SetEquals("labels", "one", "two"),
					Attribute("name", StartsWith("Provider test stack")),
					Attribute("project_root", Equals("root")),
					SetEquals("additional_project_globs", "/bacon", "/bacon/eggs/*"),
					SetEquals("git_sparse_checkout_paths", "root", "root/eggs", "becon"),
					Attribute("protect_from_deletion", Equals("true")),
					Attribute("prevent_changes_when_locked", Equals("false")),
					Attribute("enable_well_known_secret_masking", Equals("false")),
					Attribute("enable_sensitive_outputs_upload", Equals("true")),
					Attribute("lock.0.locked", Equals("false")),
					Attribute("lock.0.locked_at", Equals("0")),
					Attribute("lock.0.locked_by", Equals("")),
					Attribute("lock.0.note", Equals("")),
					Attribute("repository", Equals("demo")),
					Attribute("runner_image", Equals("custom_image:runner")),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"import_state", "prevent_changes_when_locked"},
			},
			{
				ResourceName:    resourceName,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
				ImportPlanChecks: resource.ImportPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("id"), knownvalue.StringRegexp(regexp.MustCompile("^provider-test-stack-"))),
				}},
				// import_state is write-only, so the import plans an update.
				ExpectNonEmptyPlan: true,
			},
			{
				Config: config("new description", false, true, true),
				Check: Resource(
					resourceName,
					Attribute("description", Equals("new description")),
					Attribute("protect_from_deletion", Equals("false")),
					Attribute("prevent_changes_when_locked", Equals("true")),
					Attribute("enable_well_known_secret_masking", Equals("true")),
				),
			},
		})
	})

	t.Run("with private worker pool, custom slug and autoretry", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := func(description string) string {
			return fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					after_apply          = ["ls -la", "rm -rf /"]
					after_destroy        = ["echo 'after_destroy'"]
					after_init           = ["terraform fmt -check", "tflint"]
					after_perform        = ["echo 'after_perform'"]
					after_plan           = ["echo 'after_plan'"]
					autodeploy           = true
					autoretry            = true
					before_apply         = ["ls -la", "rm -rf /"]
					before_destroy       = ["echo 'before_destroy'"]
					before_init          = ["terraform fmt -check", "tflint"]
					before_perform       = ["echo 'before_perform'"]
					before_plan          = ["echo 'before_plan'"]
					branch               = "master"
					description          = "%s"
					enable_local_preview = true
					github_action_deploy = false
					labels               = ["one", "two"]
					name                 = "Provider test stack %s"
					project_root         = "root"
					repository           = "demo"
					runner_image         = "custom_image:runner"
					slug                 = "custom-slug-%s"
					worker_pool_id       = spacelift_worker_pool.test.id
				}
				resource "spacelift_worker_pool" "test" {
					name        = "Autoretryable worker pool (%s)."
					description = "test worker pool"
				}
			`, description, randomID, randomID, randomID)
		}

		testSteps(t, []resource.TestStep{
			{
				Config: config("old description"),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("custom-slug-")),
					Attribute("after_apply.#", Equals("2")),
					Attribute("after_apply.0", Equals("ls -la")),
					Attribute("after_apply.1", Equals("rm -rf /")),
					Attribute("after_destroy.#", Equals("1")),
					Attribute("after_destroy.0", Equals("echo 'after_destroy'")),
					Attribute("after_init.#", Equals("2")),
					Attribute("after_init.0", Equals("terraform fmt -check")),
					Attribute("after_init.1", Equals("tflint")),
					Attribute("after_perform.#", Equals("1")),
					Attribute("after_perform.0", Equals("echo 'after_perform'")),
					Attribute("after_plan.#", Equals("1")),
					Attribute("after_plan.0", Equals("echo 'after_plan'")),
					Attribute("autodeploy", Equals("true")),
					Attribute("autoretry", Equals("true")),
					Attribute("before_apply.#", Equals("2")),
					Attribute("before_apply.0", Equals("ls -la")),
					Attribute("before_apply.1", Equals("rm -rf /")),
					Attribute("before_destroy.#", Equals("1")),
					Attribute("before_destroy.0", Equals("echo 'before_destroy'")),
					Attribute("before_init.#", Equals("2")),
					Attribute("before_init.0", Equals("terraform fmt -check")),
					Attribute("before_init.1", Equals("tflint")),
					Attribute("before_perform.#", Equals("1")),
					Attribute("before_perform.0", Equals("echo 'before_perform'")),
					Attribute("before_plan.#", Equals("1")),
					Attribute("before_plan.0", Equals("echo 'before_plan'")),
					Attribute("branch", Equals("master")),
					Attribute("description", Equals("old description")),
					Attribute("enable_local_preview", Equals("true")),
					Attribute("github_action_deploy", Equals("false")),
					SetEquals("labels", "one", "two"),
					Attribute("name", StartsWith("Provider test stack")),
					Attribute("project_root", Equals("root")),
					Attribute("repository", Equals("demo")),
					Attribute("runner_image", Equals("custom_image:runner")),
					Attribute("enable_well_known_secret_masking", Equals("false")),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"slug", "prevent_changes_when_locked"},
			},
			{
				Config: config("new description"),
				Check:  Resource(resourceName, Attribute("description", Equals("new description"))),
			},
		})
	})

	t.Run("unsetting fields", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		before := fmt.Sprintf(`
			resource "spacelift_stack" "test" {
				after_apply                  = ["ls -la", "rm -rf /"]
				after_destroy                = ["echo 'after_destroy'"]
				after_init                   = ["terraform fmt -check", "tflint"]
				after_perform                = ["echo 'after_perform'"]
				after_plan                   = ["echo 'after_plan'"]
				autodeploy                   = true
				before_apply                 = ["ls -la", "rm -rf /"]
				before_destroy               = ["echo 'before_destroy'"]
				before_init                  = ["terraform fmt -check", "tflint"]
				before_perform               = ["echo 'before_perform'"]
				before_plan                  = ["echo 'before_plan'"]
				branch                       = "master"
				description                  = "bacon"
				labels                       = ["one", "two"]
				name                         = "Provider test stack %s"
				project_root                 = "root"
				repository                   = "demo"
				runner_image                 = "custom_image:runner"
				terraform_version            = "1.0.1"
				terraform_workspace          = "bacon"
				terraform_smart_sanitization = true
			}
		`, randomID)

		after := fmt.Sprintf(`
			resource "spacelift_stack" "test" {
				branch         = "master"
				name           = "Provider test stack %s"
				repository     = "demo"
			}
		`, randomID)

		testSteps(t, []resource.TestStep{
			{
				Config: before,
				Check: Resource(
					resourceName,
					Attribute("after_apply.#", Equals("2")),
					Attribute("after_destroy.#", Equals("1")),
					Attribute("after_init.#", Equals("2")),
					Attribute("after_perform.#", Equals("1")),
					Attribute("after_plan.#", Equals("1")),
					Attribute("autodeploy", Equals("true")),
					Attribute("before_apply.#", Equals("2")),
					Attribute("before_destroy.#", Equals("1")),
					Attribute("before_init.#", Equals("2")),
					Attribute("before_perform.#", Equals("1")),
					Attribute("before_plan.#", Equals("1")),
					Attribute("description", Equals("bacon")),
					SetEquals("labels", "one", "two"),
					Attribute("project_root", Equals("root")),
					Attribute("runner_image", Equals("custom_image:runner")),
					Attribute("terraform_version", Equals("1.0.1")),
					Attribute("terraform_workspace", Equals("bacon")),
					Attribute("terraform_smart_sanitization", Equals("true")),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"prevent_changes_when_locked"},
			},
			{
				Config: after,
				Check: Resource(
					resourceName,
					Attribute("after_apply.#", Equals("0")),
					Attribute("after_destroy.#", Equals("0")),
					Attribute("after_init.#", Equals("0")),
					Attribute("after_perform.#", Equals("0")),
					Attribute("after_plan.#", Equals("0")),
					Attribute("autodeploy", Equals("false")),
					Attribute("before_apply.#", Equals("0")),
					Attribute("before_destroy.#", Equals("0")),
					Attribute("before_init.#", Equals("0")),
					Attribute("before_perform.#", Equals("0")),
					Attribute("before_plan.#", Equals("0")),
					Attribute("description", IsEmpty()),
					Attribute("labels.#", Equals("0")),
					Attribute("project_root", IsEmpty()),
					Attribute("runner_image", IsEmpty()),
					Attribute("terraform_version", IsEmpty()),
					Attribute("terraform_workspace", IsEmpty()),
					Attribute("terraform_smart_sanitization", Equals("false")),
				),
			},
		})
	})

	t.Run("can remove all labels", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`resource "spacelift_stack" "test" {
					name                  = "Provider test stack %s"
					branch                = "master"
					labels                = ["one", "two"]
					repository            = "demo"
				}`, randomID),
				Check: Resource(
					"spacelift_stack.test",
					SetEquals("labels", "one", "two"),
				),
			},
			{
				Config: fmt.Sprintf(`resource "spacelift_stack" "test" {
					name                  = "labelled-module-%s"
					branch                = "master"
					labels                = []
					repository            = "terraform-bacon-tasty"
				}`, randomID),
				Check: Resource(
					"spacelift_stack.test",
					SetEquals("labels"),
				),
			},
		})
	})

	t.Run("when error returned, it is explained properly", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{{
			Config: fmt.Sprintf(`
			resource "spacelift_stack" "test" {
				branch                       = "master"
				description                  = "bacon"
				name                         = "Provider test stack %s"
				project_root                 = "root"
				repository                   = "demo"
				terraform_version            = "1.0.1.1.1.1.1.1.1.1.1.1.1.1.1.1.1"
			}
		`, randomID),
			ExpectError: regexp.MustCompile(`could not create stack: stack has 1 error: terraform: invalid Terraform version constraints: improper constraint: "?1.0.1.1.1.1.1.1.1.1.1.1.1.1.1.1.1"?`),
		}})
	})

	t.Run("external state access", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: `resource "spacelift_stack" "test" {
						name                            = "External state access test ` + randomID + `"
						project_root                    = "root"
						repository                      = "demo"
						branch                          = "master"
						manage_state                    = true
					 }`,
				Check: Resource(
					"spacelift_stack.test",
					Attribute("terraform_external_state_access", Equals("false")),
				),
			},
			{
				Config: `resource "spacelift_stack" "test" {
						name                            = "External state access test ` + randomID + `"
						project_root                    = "root"
						repository                      = "demo"
						branch                          = "master"
						manage_state                    = true
						terraform_external_state_access = true
					 }`,
				Check: Resource(
					"spacelift_stack.test",
					Attribute("terraform_external_state_access", Equals("true")),
				),
			},
			{
				Config: `resource "spacelift_stack" "test" {
						name                            = "External state access test ` + randomID + `"
						project_root                    = "root"
						repository                      = "demo"
						branch                          = "master"
						manage_state                    = true
						terraform_external_state_access = true
					 }`,
				Check: Resource(
					"spacelift_stack.test",
					Attribute("terraform_external_state_access", Equals("true")),
				),
			},
			{
				Config: `resource "spacelift_stack" "test" {
						name                            = "External state access test ` + randomID + `"
						project_root                    = "root"
						repository                      = "demo"
						branch                          = "master"
						manage_state                    = false
						terraform_external_state_access = true
					 }`,
				ExpectError: regexp.MustCompile(`"terraform_external_state_access" requires "manage_state"`),
			},
		})
	})

	t.Run("with GitHub and Pulumi configuration", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				Config: getConfig(`pulumi {
						login_url = "s3://bucket"
						stack_name = "mainpl"
					}`),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),
					Attribute("pulumi.0.login_url", Equals("s3://bucket")),
					Attribute("pulumi.0.stack_name", Equals("mainpl")),
					Attribute("ansible.#", Equals("0")),
					Attribute("cloudformation.#", Equals("0")),
					Attribute("kubernetes.#", Equals("0")),
					Attribute("terragrunt.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with raw Git link", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				Config: getConfig(`raw_git {
						namespace = "bacon"
						url = "https://github.com/spacelift-io/onboarding.git"
				}`),
				Check: Resource(
					resourceName,
					Attribute("raw_git.#", Equals("1")),
					Attribute("raw_git.0.namespace", Equals("bacon")),
					Attribute("raw_git.0.url", Equals("https://github.com/spacelift-io/onboarding.git")),
				),
			},
		})
	})

	t.Run("with GitHub and CloudFormation configuration", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				Config: getConfig(`cloudformation {
						entry_template_file = "main.yaml"
						region = "eu-central-1"
						template_bucket = "s3://bucket"
						stack_name = "maincf"
					}`),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),
					Attribute("cloudformation.0.entry_template_file", Equals("main.yaml")),
					Attribute("cloudformation.0.region", Equals("eu-central-1")),
					Attribute("cloudformation.0.template_bucket", Equals("s3://bucket")),
					Attribute("cloudformation.0.stack_name", Equals("maincf")),
					Attribute("ansible.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("kubernetes.#", Equals("0")),
					Attribute("terragrunt.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with GitHub and Kubernetes (default tool) configuration", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				Config: getConfig(`kubernetes {}`),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),
					Attribute("kubernetes.0.namespace", Equals("")),
					Attribute("kubernetes.0.kubectl_version", IsNotEmpty()),
					Attribute("kubernetes.0.kubernetes_workflow_tool", Equals("KUBERNETES")),
					Attribute("ansible.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("cloudformation.#", Equals("0")),
					Attribute("terragrunt.#", Equals("0")),
				),
			},
			{
				Config: getConfig(`kubernetes {
						namespace = "myapp-prod"
					}`),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),
					Attribute("kubernetes.0.namespace", Equals("myapp-prod")),
					Attribute("kubernetes.0.kubectl_version", IsNotEmpty()),
					Attribute("kubernetes.0.kubernetes_workflow_tool", Equals("KUBERNETES")),
					Attribute("ansible.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("cloudformation.#", Equals("0")),
				),
			},
			{
				Config: getConfig(`kubernetes {
						kubectl_version = "1.2.3"
					}`),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),
					Attribute("kubernetes.0.namespace", Equals("")),
					Attribute("kubernetes.0.kubectl_version", Equals("1.2.3")),
					Attribute("kubernetes.0.kubernetes_workflow_tool", Equals("KUBERNETES")),
					Attribute("ansible.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("cloudformation.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with GitHub and Kubernetes (CUSTOM) configuration", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				Config: getConfig(`kubernetes {
						namespace = "myapp-prod"
						kubernetes_workflow_tool = "CUSTOM"
					}`),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),
					Attribute("kubernetes.0.namespace", Equals("myapp-prod")),
					Attribute("kubernetes.0.kubernetes_workflow_tool", Equals("CUSTOM")),
					Attribute("ansible.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("cloudformation.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with GitHub and Ansible configuration", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				Config: getConfig(`ansible {
						playbook = "main.yml"
					}`),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),
					Attribute("ansible.0.playbook", Equals("main.yml")),
					Attribute("cloudformation.#", Equals("0")),
					Attribute("kubernetes.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("terragrunt.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with GitHub and Terragrunt (default tool) configuration", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				Config: getConfig(`terragrunt {
						terragrunt_version = "0.45.0"
						terraform_version = "1.4.0"
						use_run_all = false
						use_smart_sanitization = true
					}`),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),

					Attribute("terragrunt.0.terragrunt_version", Equals("0.45.0")),
					Attribute("terragrunt.0.terraform_version", Equals("1.4.0")),
					Attribute("terragrunt.0.use_run_all", Equals("false")),
					Attribute("terragrunt.0.use_smart_sanitization", Equals("true")),
					Attribute("terragrunt.0.tool", Equals("TERRAFORM_FOSS")),

					Attribute("cloudformation.#", Equals("0")),
					Attribute("kubernetes.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("ansible.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with GitHub and Terragrunt (TERRAFORM_FOSS) configuration", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				Config: getConfig(`terragrunt {
						terragrunt_version = "0.55.15"
						terraform_version = "1.4.0"
						use_run_all = false
						use_smart_sanitization = true
						tool = "TERRAFORM_FOSS"
					}`),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),

					Attribute("terragrunt.0.terragrunt_version", Equals("0.55.15")),
					Attribute("terragrunt.0.terraform_version", Equals("1.4.0")),
					Attribute("terragrunt.0.use_run_all", Equals("false")),
					Attribute("terragrunt.0.use_smart_sanitization", Equals("true")),
					Attribute("terragrunt.0.tool", Equals("TERRAFORM_FOSS")),

					Attribute("cloudformation.#", Equals("0")),
					Attribute("kubernetes.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("ansible.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with GitHub and Terragrunt (OPEN_TOFU) configuration", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				Config: getConfig(`terragrunt {
						terragrunt_version = "0.55.15"
						terraform_version = "1.6.2"
						use_run_all = false
						use_smart_sanitization = true
						tool = "OPEN_TOFU"
					}`),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),

					Attribute("terragrunt.0.terragrunt_version", Equals("0.55.15")),
					Attribute("terragrunt.0.terraform_version", Equals("1.6.2")),
					Attribute("terragrunt.0.use_run_all", Equals("false")),
					Attribute("terragrunt.0.use_smart_sanitization", Equals("true")),
					Attribute("terragrunt.0.tool", Equals("OPEN_TOFU")),

					Attribute("cloudformation.#", Equals("0")),
					Attribute("kubernetes.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("ansible.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with GitHub and Terragrunt (MANUALLY_PROVISIONED) configuration", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				Config: getConfig(`terragrunt {
						terragrunt_version = "0.55.15"
						use_run_all = false
						use_smart_sanitization = true
						tool = "MANUALLY_PROVISIONED"
					}`),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),

					Attribute("terragrunt.0.terragrunt_version", Equals("0.55.15")),
					Attribute("terragrunt.0.terraform_version", Equals("")),
					Attribute("terragrunt.0.use_run_all", Equals("false")),
					Attribute("terragrunt.0.use_smart_sanitization", Equals("true")),
					Attribute("terragrunt.0.tool", Equals("MANUALLY_PROVISIONED")),

					Attribute("cloudformation.#", Equals("0")),
					Attribute("kubernetes.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("ansible.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with GitHub and Terragrunt changing configuration scenarios", func(t *testing.T) {
		name := "terragrunt-switch-testing-" + acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		config := func(body string) string {
			return `
				resource "spacelift_stack" "test" {
					branch = "master"
					name = "` + name + `"
					project_root = "root"
					repository = "demo"
					runner_image = "custom_image:runner"
					autodeploy = true
					terragrunt {
						` + body + `
					}
				}
			`
		}
		testSteps(t, []resource.TestStep{
			{
				Config: config(`
					tool = "TERRAFORM_FOSS"
				`),
				Check: Resource(
					"spacelift_stack.test",
					Attribute("terragrunt.0.tool", Equals("TERRAFORM_FOSS")),
					Attribute("terragrunt.0.terraform_version", IsNotEmpty()),
				),
			},
			{ // Change to OPEN_TOFU
				Config: config(`
					tool = "OPEN_TOFU"
				`),
				Check: Resource(
					"spacelift_stack.test",
					Attribute("terragrunt.0.tool", Equals("OPEN_TOFU")),
					Attribute("terragrunt.0.terraform_version", IsNotEmpty()),
				),
			},
			{ // Change to TERRAFORM with specific version
				Config: config(`
					tool = "TERRAFORM_FOSS"
					terraform_version = "1.5.6"
				`),
				Check: Resource(
					"spacelift_stack.test",
					Attribute("terragrunt.0.tool", Equals("TERRAFORM_FOSS")),
					Attribute("terragrunt.0.terraform_version", Equals("1.5.6")),
				),
			},
			{ // Change to OPEN_TOFU with specific version
				Config: config(`
					tool = "OPEN_TOFU"
					terraform_version = "1.6.2"
				`),
				Check: Resource(
					"spacelift_stack.test",
					Attribute("terragrunt.0.tool", Equals("OPEN_TOFU")),
					Attribute("terragrunt.0.terraform_version", Equals("1.6.2")),
				),
			},
			{ // Change to TERRAFORM without version specified
				Config: config(`
					tool = "TERRAFORM_FOSS"
				`),
				Check: Resource(
					"spacelift_stack.test",
					Attribute("terragrunt.0.tool", Equals("TERRAFORM_FOSS")),
					Attribute("terragrunt.0.terraform_version", NotEquals("1.6.2")),
				),
			},
			{ // Change to OPEN_TODU with invalid version
				Config: config(`
					tool = "OPEN_TOFU"
					terraform_version = "1.5.6"
				`),
				ExpectError: regexp.MustCompile(`could not update stack: stack has 1 error: terragrunt: no supported OpenTofu version ([^ ]* - [^ ]*) satisfies constraints "1.5.6"`),
			},
			{ // Change to TERRAFORM with invalid version
				Config: config(`
					tool = "TERRAFORM_FOSS"
					terraform_version = "1.6.2"
				`),
				ExpectError: regexp.MustCompile(`could not update stack: stack has 1 error: terragrunt: no supported Terraform version ([^ ]* - [^ ]*) satisfies constraints "1.6.2"`),
			},
			{ // Change to MANUALLY PROVISIONED
				Config: config(`
					tool = "MANUALLY_PROVISIONED"
				`),
				Check: Resource(
					"spacelift_stack.test",
					Attribute("terragrunt.0.tool", Equals("MANUALLY_PROVISIONED")),
					Attribute("terragrunt.0.terraform_version", IsEmpty()),
				),
			},
			{ // Back to OPEN_TOFU
				Config: config(`
					tool = "OPEN_TOFU"
				`),
				Check: Resource(
					"spacelift_stack.test",
					Attribute("terragrunt.0.tool", Equals("OPEN_TOFU")),
					Attribute("terragrunt.0.terraform_version", IsNotEmpty()),
				),
			},
		})
	})

	t.Run("with Terragrunt use_state_management", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					name         = "Provider test stack terragrunt state %s"
					project_root = "root"
					repository   = "demo"
					manage_state = false
					terragrunt {
						terragrunt_version = "0.45.0"
						terraform_version  = "1.4.0"
						use_run_all        = false
						use_state_management = false
					}
				}
			`, randomID),
				Check: Resource(
					resourceName,
					Attribute("terragrunt.0.use_state_management", Equals("false")),
					Attribute("manage_state", Equals("false")),
				),
			},
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					name         = "Provider test stack terragrunt state %s"
					project_root = "root"
					repository   = "demo"
					manage_state = false
					terragrunt {
						terragrunt_version = "0.45.0"
						terraform_version  = "1.4.0"
						use_run_all        = false
						use_state_management = true
					}
				}
			`, randomID),
				Check: Resource(
					resourceName,
					Attribute("terragrunt.0.use_state_management", Equals("true")),
					Attribute("manage_state", Equals("false")),
				),
			},
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					name         = "Provider test stack terragrunt state %s"
					project_root = "root"
					repository   = "demo"
					manage_state = true
					terragrunt {
						terragrunt_version = "0.45.0"
						terraform_version  = "1.4.0"
						use_run_all        = false
						use_state_management = true
					}
				}
			`, randomID),
				Check: Resource(
					resourceName,
					Attribute("terragrunt.0.use_state_management", Equals("true")),
					Attribute("manage_state", Equals("true")),
				),
			},
		})
	})

	t.Run("vendor migration roundtrip preserves state management without replacement", func(t *testing.T) {
		for _, stateManaged := range []bool{true, false} {
			t.Run(fmt.Sprintf("state_managed=%t", stateManaged), func(t *testing.T) {
				randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

				testSteps(t, []resource.TestStep{
					{
						Config: fmt.Sprintf(`
						resource "spacelift_stack" "test" {
							branch       = "master"
							name         = "Provider test stack tg migr %s"
							project_root = "root"
							repository   = "demo"
							manage_state = %t
						}
					`, randomID, stateManaged),
						Check: Resource(
							resourceName,
							Attribute("manage_state", Equals(fmt.Sprintf("%t", stateManaged))),
						),
					},
					{
						Config: fmt.Sprintf(`
						resource "spacelift_stack" "test" {
							branch       = "master"
							name         = "Provider test stack tg migr %s"
							project_root = "root"
							repository   = "demo"
							manage_state = %t
							terragrunt {
								terragrunt_version   = "0.45.0"
								terraform_version    = "1.4.0"
								use_run_all          = false
								use_state_management = %t
							}
						}
					`, randomID, stateManaged, stateManaged),
						Check: Resource(
							resourceName,
							Attribute("terragrunt.0.use_state_management", Equals(fmt.Sprintf("%t", stateManaged))),
						),
					},
					{
						Config: fmt.Sprintf(`
						resource "spacelift_stack" "test" {
							branch       = "master"
							name         = "Provider test stack tg migr %s"
							project_root = "root"
							repository   = "demo"
							manage_state = %t
							labels       = ["terragrunt"]
						}
					`, randomID, stateManaged),
						Check: Resource(
							resourceName,
							Attribute("manage_state", Equals(fmt.Sprintf("%t", stateManaged))),
						),
					},
				})
			})
		}
	})

	t.Run("vendor migration rejects a stack with a Terraform workspace", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`
					resource "spacelift_stack" "test" {
						branch              = "master"
						name                = "Provider test stack tg migr ws %s"
						project_root        = "root"
						repository          = "demo"
						terraform_workspace = "production"
					}
				`, randomID),
			},
			{
				Config: fmt.Sprintf(`
					resource "spacelift_stack" "test" {
						branch       = "master"
						name         = "Provider test stack tg migr ws %s"
						project_root = "root"
						repository   = "demo"
						terragrunt {
							terragrunt_version = "0.67.16"
							tool               = "TERRAFORM_FOSS"
						}
					}
				`, randomID),
				ExpectError: regexp.MustCompile(`cannot migrate a stack with a Terraform workspace \("production"\) to Terragrunt`),
			},
		})
	})

	t.Run("vendor migration rejects a stack with the CUSTOM workflow tool", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`
					resource "spacelift_stack" "test" {
						branch                  = "master"
						name                    = "Provider test stack tg migr wt %s"
						project_root            = "root"
						repository              = "demo"
						terraform_workflow_tool = "CUSTOM"
					}
				`, randomID),
			},
			{
				Config: fmt.Sprintf(`
					resource "spacelift_stack" "test" {
						branch       = "master"
						name         = "Provider test stack tg migr wt %s"
						project_root = "root"
						repository   = "demo"
						terragrunt {
							terragrunt_version = "0.67.16"
							tool               = "TERRAFORM_FOSS"
						}
					}
				`, randomID),
				ExpectError: regexp.MustCompile(`cannot migrate a stack with the "CUSTOM" workflow tool to Terragrunt`),
			},
		})
	})

	t.Run("vendor migration rejects state management change", func(t *testing.T) {
		t.Run("forward manage_state=true to use_state_management=false", func(t *testing.T) {
			randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

			testSteps(t, []resource.TestStep{
				{
					Config: fmt.Sprintf(`
					resource "spacelift_stack" "test" {
						branch       = "master"
						name         = "Provider test stack tg migr err %s"
						project_root = "root"
						repository   = "demo"
						manage_state = true
					}
				`, randomID),
				},
				{
					Config: fmt.Sprintf(`
					resource "spacelift_stack" "test" {
						branch       = "master"
						name         = "Provider test stack tg migr err %s"
						project_root = "root"
						repository   = "demo"
						manage_state = true
						terragrunt {
							terragrunt_version   = "0.45.0"
							terraform_version    = "1.4.0"
							use_run_all          = false
							use_state_management = false
						}
					}
				`, randomID),
					ExpectError: regexp.MustCompile(`cannot change state management during vendor migration`),
				},
			})
		})

		t.Run("forward manage_state=false to use_state_management=true", func(t *testing.T) {
			randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

			testSteps(t, []resource.TestStep{
				{
					Config: fmt.Sprintf(`
					resource "spacelift_stack" "test" {
						branch       = "master"
						name         = "Provider test stack tg migr err2 %s"
						project_root = "root"
						repository   = "demo"
						manage_state = false
					}
				`, randomID),
				},
				{
					Config: fmt.Sprintf(`
					resource "spacelift_stack" "test" {
						branch       = "master"
						name         = "Provider test stack tg migr err2 %s"
						project_root = "root"
						repository   = "demo"
						manage_state = false
						terragrunt {
							terragrunt_version   = "0.45.0"
							terraform_version    = "1.4.0"
							use_run_all          = false
							use_state_management = true
						}
					}
				`, randomID),
					ExpectError: regexp.MustCompile(`cannot change state management during vendor migration`),
				},
			})
		})

		t.Run("reverse use_state_management=true to manage_state=false", func(t *testing.T) {
			randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

			testSteps(t, []resource.TestStep{
				{
					Config: fmt.Sprintf(`
					resource "spacelift_stack" "test" {
						branch       = "master"
						name         = "Provider test stack tg migr err3 %s"
						project_root = "root"
						repository   = "demo"
						manage_state = false
						terragrunt {
							terragrunt_version   = "0.45.0"
							terraform_version    = "1.4.0"
							use_run_all          = false
							use_state_management = true
						}
					}
				`, randomID),
				},
				{
					Config: fmt.Sprintf(`
					resource "spacelift_stack" "test" {
						branch       = "master"
						name         = "Provider test stack tg migr err3 %s"
						project_root = "root"
						repository   = "demo"
						manage_state = false
					}
				`, randomID),
					ExpectError: regexp.MustCompile(`cannot change state management during vendor migration`),
				},
			})
		})

		t.Run("reverse use_state_management=false to manage_state=true", func(t *testing.T) {
			randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

			testSteps(t, []resource.TestStep{
				{
					Config: fmt.Sprintf(`
					resource "spacelift_stack" "test" {
						branch       = "master"
						name         = "Provider test stack tg migr err4 %s"
						project_root = "root"
						repository   = "demo"
						manage_state = false
						terragrunt {
							terragrunt_version   = "0.45.0"
							terraform_version    = "1.4.0"
							use_run_all          = false
							use_state_management = false
						}
					}
				`, randomID),
				},
				{
					Config: fmt.Sprintf(`
					resource "spacelift_stack" "test" {
						branch       = "master"
						name         = "Provider test stack tg migr err4 %s"
						project_root = "root"
						repository   = "demo"
						manage_state = true
					}
				`, randomID),
					ExpectError: regexp.MustCompile(`cannot change state management during vendor migration`),
				},
			})
		})
	})

	t.Run("with Terragrunt skip_replan_when_run_all", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					name         = "Provider test stack terragrunt skip replan %s"
					project_root = "root"
					repository   = "demo"
					terragrunt {
						terragrunt_version       = "0.45.0"
						terraform_version        = "1.4.0"
						use_run_all              = true
						skip_replan_when_run_all = false
					}
				}
			`, randomID),
				Check: Resource(
					resourceName,
					Attribute("terragrunt.0.skip_replan_when_run_all", Equals("false")),
				),
			},
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					name         = "Provider test stack terragrunt skip replan %s"
					project_root = "root"
					repository   = "demo"
					terragrunt {
						terragrunt_version       = "0.45.0"
						terraform_version        = "1.4.0"
						use_run_all              = true
						skip_replan_when_run_all = true
					}
				}
			`, randomID),
				Check: Resource(
					resourceName,
					Attribute("terragrunt.0.skip_replan_when_run_all", Equals("true")),
				),
			},
		})
	})

	t.Run("with Terragrunt skip_replan", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					name         = "Provider test stack terragrunt skip replan %s"
					project_root = "root"
					repository   = "demo"
					terragrunt {
						terragrunt_version = "0.45.0"
						terraform_version  = "1.4.0"
						use_run_all        = false
						skip_replan        = false
					}
				}
			`, randomID),
				Check: Resource(
					resourceName,
					Attribute("terragrunt.0.skip_replan", Equals("false")),
				),
			},
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					name         = "Provider test stack terragrunt skip replan %s"
					project_root = "root"
					repository   = "demo"
					terragrunt {
						terragrunt_version = "0.45.0"
						terraform_version  = "1.4.0"
						use_run_all        = false
						skip_replan        = true
					}
				}
			`, randomID),
				Check: Resource(
					resourceName,
					Attribute("terragrunt.0.skip_replan", Equals("true")),
				),
			},
		})
	})

	t.Run("with Terragrunt prefix_resource_names_with_module_name", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					name         = "Provider test stack terragrunt prefix resource names %s"
					project_root = "root"
					repository   = "demo"
					terragrunt {
						terragrunt_version = "0.45.0"
						terraform_version  = "1.4.0"
					}
				}
			`, randomID),
				Check: Resource(
					resourceName,
					Attribute("terragrunt.0.prefix_resource_names_with_module_name", Equals("false")),
				),
			},
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					name         = "Provider test stack terragrunt prefix resource names %s"
					project_root = "root"
					repository   = "demo"
					terragrunt {
						terragrunt_version                     = "0.45.0"
						terraform_version                      = "1.4.0"
						prefix_resource_names_with_module_name = true
					}
				}
			`, randomID),
				Check: Resource(
					resourceName,
					Attribute("terragrunt.0.prefix_resource_names_with_module_name", Equals("true")),
				),
			},
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					name         = "Provider test stack terragrunt prefix resource names %s"
					project_root = "root"
					repository   = "demo"
					terragrunt {
						terragrunt_version                     = "0.45.0"
						terraform_version                      = "1.4.0"
						prefix_resource_names_with_module_name = false
					}
				}
			`, randomID),
				Check: Resource(
					resourceName,
					Attribute("terragrunt.0.prefix_resource_names_with_module_name", Equals("false")),
				),
			},
		})
	})

	t.Run("with GitHub and OpenTofu (default) configuration", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				Config: getConfig(`opentofu {}`),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),

					Attribute("opentofu.0.enable_cpu_profiling", Equals("true")),
					Attribute("opentofu.0.logging.0.concise", Equals("true")),
					Attribute("opentofu.0.use_smart_sanitization", Equals("true")),
					Attribute("opentofu.0.external_state_access", Equals("false")),
					Attribute("opentofu.0.workflow_tool", Equals("OPENTOFU")),

					Attribute("cloudformation.#", Equals("0")),
					Attribute("kubernetes.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("ansible.#", Equals("0")),
					Attribute("terragrunt.#", Equals("0")),
				),
			},
			{
				Config: getConfig(`opentofu {
						enable_cpu_profiling = false
					}`),
				Check: Resource(
					resourceName,
					Attribute("opentofu.0.enable_cpu_profiling", Equals("false")),
				),
			},
			{
				// The attribute is Computed: omitting it must keep the stored
				// value instead of resetting it to the API default. The
				// workspace change forces an update, so the backend receives
				// a null enableCPUProfiling.
				Config: getConfig(`opentofu {
						workspace = "cpu-profiling-keep"
					}`),
				Check: Resource(
					resourceName,
					Attribute("opentofu.0.workspace", Equals("cpu-profiling-keep")),
					Attribute("opentofu.0.enable_cpu_profiling", Equals("false")),
				),
			},
		})
	})

	t.Run("with GitHub and OpenTofu (explicit settings) configuration", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				Config: getConfig(`opentofu {
						version                = "1.8.0"
						workspace              = "test-workspace"
						enable_cpu_profiling   = true
						logging {
							concise = false
						}
						use_smart_sanitization = false
						external_state_access  = true
					}`),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),

					Attribute("opentofu.0.version", Equals("1.8.0")),
					Attribute("opentofu.0.workspace", Equals("test-workspace")),
					Attribute("opentofu.0.enable_cpu_profiling", Equals("true")),
					Attribute("opentofu.0.logging.0.concise", Equals("false")),
					Attribute("opentofu.0.use_smart_sanitization", Equals("false")),
					Attribute("opentofu.0.external_state_access", Equals("true")),
					Attribute("opentofu.0.workflow_tool", Equals("OPENTOFU")),

					Attribute("cloudformation.#", Equals("0")),
					Attribute("kubernetes.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("ansible.#", Equals("0")),
					Attribute("terragrunt.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with GitHub and OpenTofu (custom workflow tool) configuration", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				// The `version` attribute cannot be set together with a
				// `CUSTOM` workflow tool, as the API rejects that combination.
				Config: getConfig(`opentofu {
						workspace              = "test-workspace"
						enable_cpu_profiling   = false
						logging {
							concise = false
						}
						use_smart_sanitization = false
						external_state_access  = true
						workflow_tool          = "CUSTOM"
					}`),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),

					Attribute("opentofu.0.workspace", Equals("test-workspace")),
					Attribute("opentofu.0.enable_cpu_profiling", Equals("false")),
					Attribute("opentofu.0.logging.0.concise", Equals("false")),
					Attribute("opentofu.0.use_smart_sanitization", Equals("false")),
					Attribute("opentofu.0.external_state_access", Equals("true")),
					Attribute("opentofu.0.workflow_tool", Equals("CUSTOM")),

					Attribute("cloudformation.#", Equals("0")),
					Attribute("kubernetes.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("ansible.#", Equals("0")),
					Attribute("terragrunt.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with GitHub and no vendor-specific configuration", func(t *testing.T) {
		testSteps(t, []resource.TestStep{
			{
				Config: getConfig(``),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),
					Attribute("after_apply.#", Equals("2")),
					Attribute("after_apply.0", Equals("ls -la")),
					Attribute("after_apply.1", Equals("rm -rf /")),
					Attribute("after_destroy.#", Equals("1")),
					Attribute("after_destroy.0", Equals("echo 'after_destroy'")),
					Attribute("after_init.#", Equals("2")),
					Attribute("after_init.0", Equals("terraform fmt -check")),
					Attribute("after_init.1", Equals("tflint")),
					Attribute("after_perform.#", Equals("1")),
					Attribute("after_perform.0", Equals("echo 'after_perform'")),
					Attribute("after_plan.#", Equals("1")),
					Attribute("after_plan.0", Equals("echo 'after_plan'")),
					Attribute("autodeploy", Equals("true")),
					Attribute("autoretry", Equals("false")),
					Attribute("before_apply.#", Equals("2")),
					Attribute("before_apply.0", Equals("ls -la")),
					Attribute("before_apply.1", Equals("rm -rf /")),
					Attribute("before_destroy.#", Equals("1")),
					Attribute("before_destroy.0", Equals("echo 'before_destroy'")),
					Attribute("before_init.#", Equals("2")),
					Attribute("before_init.0", Equals("terraform fmt -check")),
					Attribute("before_init.1", Equals("tflint")),
					Attribute("before_perform.#", Equals("1")),
					Attribute("before_perform.0", Equals("echo 'before_perform'")),
					Attribute("before_plan.#", Equals("1")),
					Attribute("before_plan.0", Equals("echo 'before_plan'")),
					Attribute("branch", Equals("master")),
					SetEquals("labels", "one", "two"),
					Attribute("name", StartsWith("Provider test stack")),
					Attribute("project_root", Equals("root")),
					Attribute("repository", Equals("demo")),
					Attribute("runner_image", Equals("custom_image:runner")),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"prevent_changes_when_locked"},
			},
			{
				Config: getConfig(``),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),
					Attribute("after_apply.#", Equals("2")),
					Attribute("after_apply.0", Equals("ls -la")),
					Attribute("after_apply.1", Equals("rm -rf /")),
					Attribute("after_destroy.#", Equals("1")),
					Attribute("after_destroy.0", Equals("echo 'after_destroy'")),
					Attribute("after_init.#", Equals("2")),
					Attribute("after_init.0", Equals("terraform fmt -check")),
					Attribute("after_init.1", Equals("tflint")),
					Attribute("after_perform.#", Equals("1")),
					Attribute("after_perform.0", Equals("echo 'after_perform'")),
					Attribute("after_plan.#", Equals("1")),
					Attribute("after_plan.0", Equals("echo 'after_plan'")),
					Attribute("autodeploy", Equals("true")),
					Attribute("autoretry", Equals("false")),
					Attribute("before_apply.#", Equals("2")),
					Attribute("before_apply.0", Equals("ls -la")),
					Attribute("before_apply.1", Equals("rm -rf /")),
					Attribute("before_destroy.#", Equals("1")),
					Attribute("before_destroy.0", Equals("echo 'before_destroy'")),
					Attribute("before_init.#", Equals("2")),
					Attribute("before_init.0", Equals("terraform fmt -check")),
					Attribute("before_init.1", Equals("tflint")),
					Attribute("before_perform.#", Equals("1")),
					Attribute("before_perform.0", Equals("echo 'before_perform'")),
					Attribute("before_plan.#", Equals("1")),
					Attribute("before_plan.0", Equals("echo 'before_plan'")),
					Attribute("branch", Equals("master")),
					SetEquals("labels", "one", "two"),
					Attribute("name", StartsWith("Provider test stack")),
					Attribute("project_root", Equals("root")),
					Attribute("repository", Equals("demo")),
					Attribute("runner_image", Equals("custom_image:runner")),
					Attribute("ansible.#", Equals("0")),
					Attribute("cloudformation.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("kubernetes.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with terraform_version", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "this" {
					branch                  = "master"
					name                    = "Provider test stack workflow_tool default %s"
					project_root            = "root"
					repository              = "demo"
				}
			`, randomID),
				Check: Resource(
					"spacelift_stack.this",
					Attribute("terraform_version", IsEmpty()),
				),
			},
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "this" {
					branch                  = "master"
					name                    = "Provider test stack workflow_tool default %s"
					project_root            = "root"
					repository              = "demo"
					terraform_version       = null
				}
			`, randomID),
				Check: Resource(
					"spacelift_stack.this",
					Attribute("terraform_version", IsEmpty()),
				),
			},
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "this" {
					branch                  = "master"
					name                    = "Provider test stack workflow_tool default %s"
					project_root            = "root"
					repository              = "demo"
					terraform_version       = "1.5.7"
				}
			`, randomID),
				Check: Resource(
					"spacelift_stack.this",
					Attribute("terraform_version", Equals("1.5.7")),
				),
			},
		})
	})

	t.Run("terraform_external_state_access with Terragrunt use_state_management", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			// Test that external access works with use_state_management=true
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch                         = "master"
					name                           = "Provider test external access %s"
					project_root                   = "root"
					repository                     = "demo"
					manage_state                   = false
					terraform_external_state_access = true
					terragrunt {
						terragrunt_version      = "0.45.0"
						terraform_version       = "1.4.0"
						use_run_all             = false
						use_state_management    = true
					}
				}
			`, randomID),
				Check: Resource(
					resourceName,
					Attribute("terraform_external_state_access", Equals("true")),
					Attribute("manage_state", Equals("false")),
					Attribute("terragrunt.0.use_state_management", Equals("true")),
				),
			},
			// Test that external access fails without state management
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch                         = "master"
					name                           = "Provider test external access %s"
					project_root                   = "root"
					repository                     = "demo"
					manage_state                   = false
					terraform_external_state_access = true
					terragrunt {
						terragrunt_version      = "0.45.0"
						terraform_version       = "1.4.0"
						use_run_all             = false
						use_state_management    = false
					}
				}
			`, randomID),
				ExpectError: regexp.MustCompile(`"terraform_external_state_access" requires "manage_state" or "terragrunt.use_state_management" to be true`),
			},
		})
	})
}

func TestStackResourceSpace(t *testing.T) {
	t.Parallel()

	const resourceName = "spacelift_stack.test"

	t.Run("with GitHub and no state import", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := func(description string, protectFromDeletion bool) string {
			return fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					after_apply           = ["ls -la", "rm -rf /"]
					after_destroy         = ["echo 'after_destroy'"]
					after_init            = ["terraform fmt -check", "tflint"]
					after_perform         = ["echo 'after_perform'"]
					after_plan            = ["echo 'after_plan'"]
					autodeploy            = true
					autoretry             = false
					before_apply          = ["ls -la", "rm -rf /"]
					before_destroy        = ["echo 'before_destroy'"]
					before_init           = ["terraform fmt -check", "tflint"]
					before_perform        = ["echo 'before_perform'"]
					before_plan           = ["echo 'before_plan'"]
					branch                = "master"
					description           = "%s"
					import_state          = "{}"
					labels                = ["one", "two"]
					name                  = "Provider test stack %s"
					project_root          = "root"
					protect_from_deletion = %t
					repository            = "demo"
					runner_image          = "custom_image:runner"
					space_id              = "root"
				}
			`, description, randomID, protectFromDeletion)
		}

		const resourceName = "spacelift_stack.test"

		testSteps(t, []resource.TestStep{
			{
				Config: config("old description", true),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack-")),
					Attribute("after_apply.#", Equals("2")),
					Attribute("after_apply.0", Equals("ls -la")),
					Attribute("after_apply.1", Equals("rm -rf /")),
					Attribute("after_destroy.#", Equals("1")),
					Attribute("after_destroy.0", Equals("echo 'after_destroy'")),
					Attribute("after_init.#", Equals("2")),
					Attribute("after_init.0", Equals("terraform fmt -check")),
					Attribute("after_init.1", Equals("tflint")),
					Attribute("after_perform.#", Equals("1")),
					Attribute("after_perform.0", Equals("echo 'after_perform'")),
					Attribute("after_plan.#", Equals("1")),
					Attribute("after_plan.0", Equals("echo 'after_plan'")),
					Attribute("autodeploy", Equals("true")),
					Attribute("autoretry", Equals("false")),
					Attribute("before_apply.#", Equals("2")),
					Attribute("before_apply.0", Equals("ls -la")),
					Attribute("before_apply.1", Equals("rm -rf /")),
					Attribute("before_destroy.#", Equals("1")),
					Attribute("before_destroy.0", Equals("echo 'before_destroy'")),
					Attribute("before_init.#", Equals("2")),
					Attribute("before_init.0", Equals("terraform fmt -check")),
					Attribute("before_init.1", Equals("tflint")),
					Attribute("before_perform.#", Equals("1")),
					Attribute("before_perform.0", Equals("echo 'before_perform'")),
					Attribute("before_plan.#", Equals("1")),
					Attribute("before_plan.0", Equals("echo 'before_plan'")),
					Attribute("branch", Equals("master")),
					Attribute("description", Equals("old description")),
					Attribute("github_action_deploy", Equals("true")),
					SetEquals("labels", "one", "two"),
					Attribute("name", StartsWith("Provider test stack")),
					Attribute("project_root", Equals("root")),
					Attribute("protect_from_deletion", Equals("true")),
					Attribute("prevent_changes_when_locked", Equals("false")),
					Attribute("repository", Equals("demo")),
					Attribute("runner_image", Equals("custom_image:runner")),
					Attribute("space_id", Equals("root")),
					Attribute("lock.0.locked", Equals("false")),
					Attribute("lock.0.locked_at", Equals("0")),
					Attribute("lock.0.locked_by", Equals("")),
					Attribute("lock.0.note", Equals("")),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"import_state", "prevent_changes_when_locked"},
			},
			{
				Config: config("new description", false),
				Check: Resource(
					resourceName,
					Attribute("description", Equals("new description")),
					Attribute("protect_from_deletion", Equals("false")),
				),
			},
		})
	})

	t.Run("with private worker pool, custom slug and autoretry", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := func(description string) string {
			return fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					after_apply          = ["ls -la", "rm -rf /"]
					after_destroy        = ["echo 'after_destroy'"]
					after_init           = ["terraform fmt -check", "tflint"]
					after_perform        = ["echo 'after_perform'"]
					after_plan           = ["echo 'after_plan'"]
					autodeploy           = true
					autoretry            = true
					before_apply         = ["ls -la", "rm -rf /"]
					before_destroy       = ["echo 'before_destroy'"]
					before_init          = ["terraform fmt -check", "tflint"]
					before_perform       = ["echo 'before_perform'"]
					before_plan          = ["echo 'before_plan'"]
					branch               = "master"
					description          = "%s"
					enable_local_preview = true
					github_action_deploy = false
					labels               = ["one", "two"]
					name                 = "Provider test stack %s"
					project_root         = "root"
					repository           = "demo"
					runner_image         = "custom_image:runner"
					slug                 = "custom-slug-%s"
					worker_pool_id       = spacelift_worker_pool.test.id
				}

				resource "spacelift_worker_pool" "test" {
					name        = "Autoretryable worker pool (%s)."
					description = "test worker pool"
				}
			`, description, randomID, randomID, randomID)
		}

		testSteps(t, []resource.TestStep{
			{
				Config: config("old description"),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("custom-slug-")),
					Attribute("after_apply.#", Equals("2")),
					Attribute("after_apply.0", Equals("ls -la")),
					Attribute("after_apply.1", Equals("rm -rf /")),
					Attribute("after_destroy.#", Equals("1")),
					Attribute("after_destroy.0", Equals("echo 'after_destroy'")),
					Attribute("after_init.#", Equals("2")),
					Attribute("after_init.0", Equals("terraform fmt -check")),
					Attribute("after_init.1", Equals("tflint")),
					Attribute("after_perform.#", Equals("1")),
					Attribute("after_perform.0", Equals("echo 'after_perform'")),
					Attribute("after_plan.#", Equals("1")),
					Attribute("after_plan.0", Equals("echo 'after_plan'")),
					Attribute("autodeploy", Equals("true")),
					Attribute("autoretry", Equals("true")),
					Attribute("before_apply.#", Equals("2")),
					Attribute("before_apply.0", Equals("ls -la")),
					Attribute("before_apply.1", Equals("rm -rf /")),
					Attribute("before_destroy.#", Equals("1")),
					Attribute("before_destroy.0", Equals("echo 'before_destroy'")),
					Attribute("before_init.#", Equals("2")),
					Attribute("before_init.0", Equals("terraform fmt -check")),
					Attribute("before_init.1", Equals("tflint")),
					Attribute("before_perform.#", Equals("1")),
					Attribute("before_perform.0", Equals("echo 'before_perform'")),
					Attribute("before_plan.#", Equals("1")),
					Attribute("before_plan.0", Equals("echo 'before_plan'")),
					Attribute("branch", Equals("master")),
					Attribute("description", Equals("old description")),
					Attribute("enable_local_preview", Equals("true")),
					Attribute("github_action_deploy", Equals("false")),
					SetEquals("labels", "one", "two"),
					Attribute("name", StartsWith("Provider test stack")),
					Attribute("project_root", Equals("root")),
					Attribute("repository", Equals("demo")),
					Attribute("runner_image", Equals("custom_image:runner")),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"slug", "prevent_changes_when_locked"},
			},
			{
				Config: config("new description"),
				Check:  Resource(resourceName, Attribute("description", Equals("new description"))),
			},
		})
	})

	t.Run("with GitHub and Pulumi", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`resource "spacelift_stack" "test" {
					after_apply         = ["ls -la", "rm -rf /"]
					after_destroy       = ["echo 'after_destroy'"]
					after_init          = ["terraform fmt -check", "tflint"]
					after_perform       = ["echo 'after_perform'"]
					after_plan          = ["echo 'after_plan'"]
					autodeploy          = true
					autoretry           = false
					before_apply        = ["ls -la", "rm -rf /"]
					before_destroy      = ["echo 'before_destroy'"]
					before_init         = ["terraform fmt -check", "tflint"]
					before_perform      = ["echo 'before_perform'"]
					before_plan         = ["echo 'before_plan'"]
					allow_run_promotion = false
					branch              = "master"
					labels              = ["one", "two"]
					name                = "Provider test stack %s"
					project_root        = "root"
					repository          = "demo"
					runner_image        = "custom_image:runner"
					pulumi {
							login_url = "s3://bucket"
							stack_name = "mainpl"
					}
				}`, randomID),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),
					Attribute("after_apply.#", Equals("2")),
					Attribute("after_apply.0", Equals("ls -la")),
					Attribute("after_apply.1", Equals("rm -rf /")),
					Attribute("after_destroy.#", Equals("1")),
					Attribute("after_destroy.0", Equals("echo 'after_destroy'")),
					Attribute("after_init.#", Equals("2")),
					Attribute("after_init.0", Equals("terraform fmt -check")),
					Attribute("after_init.1", Equals("tflint")),
					Attribute("after_perform.#", Equals("1")),
					Attribute("after_perform.0", Equals("echo 'after_perform'")),
					Attribute("after_plan.#", Equals("1")),
					Attribute("after_plan.0", Equals("echo 'after_plan'")),
					Attribute("autodeploy", Equals("true")),
					Attribute("autoretry", Equals("false")),
					Attribute("before_apply.#", Equals("2")),
					Attribute("before_apply.0", Equals("ls -la")),
					Attribute("before_apply.1", Equals("rm -rf /")),
					Attribute("before_destroy.#", Equals("1")),
					Attribute("before_destroy.0", Equals("echo 'before_destroy'")),
					Attribute("before_init.#", Equals("2")),
					Attribute("before_init.0", Equals("terraform fmt -check")),
					Attribute("before_init.1", Equals("tflint")),
					Attribute("before_perform.#", Equals("1")),
					Attribute("before_perform.0", Equals("echo 'before_perform'")),
					Attribute("before_plan.#", Equals("1")),
					Attribute("before_plan.0", Equals("echo 'before_plan'")),
					Attribute("allow_run_promotion", Equals("false")),
					Attribute("branch", Equals("master")),
					SetEquals("labels", "one", "two"),
					Attribute("name", StartsWith("Provider test stack")),
					Attribute("project_root", Equals("root")),
					Attribute("repository", Equals("demo")),
					Attribute("runner_image", Equals("custom_image:runner")),
					Attribute("pulumi.0.login_url", Equals("s3://bucket")),
					Attribute("pulumi.0.stack_name", Equals("mainpl")),
					Attribute("ansible.#", Equals("0")),
					Attribute("cloudformation.#", Equals("0")),
					Attribute("kubernetes.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with GitHub and Cloudformation", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`resource "spacelift_stack" "test" {
					after_apply    = ["ls -la", "rm -rf /"]
					after_destroy  = ["echo 'after_destroy'"]
					after_init     = ["terraform fmt -check", "tflint"]
					after_perform  = ["echo 'after_perform'"]
					after_plan     = ["echo 'after_plan'"]
					autodeploy     = true
					autoretry      = false
					before_apply   = ["ls -la", "rm -rf /"]
					before_destroy = ["echo 'before_destroy'"]
					before_init    = ["terraform fmt -check", "tflint"]
					before_perform = ["echo 'before_perform'"]
					before_plan    = ["echo 'before_plan'"]
					branch         = "master"
					labels         = ["one", "two"]
					name           = "Provider test stack %s"
					project_root   = "root"
					repository     = "demo"
					runner_image   = "custom_image:runner"
					cloudformation {
						entry_template_file = "main.yaml"
						region = "eu-central-1"
						template_bucket = "s3://bucket"
						stack_name = "maincf"
					}
				}`, randomID),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),
					Attribute("after_apply.#", Equals("2")),
					Attribute("after_apply.0", Equals("ls -la")),
					Attribute("after_apply.1", Equals("rm -rf /")),
					Attribute("after_destroy.#", Equals("1")),
					Attribute("after_destroy.0", Equals("echo 'after_destroy'")),
					Attribute("after_init.#", Equals("2")),
					Attribute("after_init.0", Equals("terraform fmt -check")),
					Attribute("after_init.1", Equals("tflint")),
					Attribute("after_perform.#", Equals("1")),
					Attribute("after_perform.0", Equals("echo 'after_perform'")),
					Attribute("after_plan.#", Equals("1")),
					Attribute("after_plan.0", Equals("echo 'after_plan'")),
					Attribute("autodeploy", Equals("true")),
					Attribute("autoretry", Equals("false")),
					Attribute("before_apply.#", Equals("2")),
					Attribute("before_apply.0", Equals("ls -la")),
					Attribute("before_apply.1", Equals("rm -rf /")),
					Attribute("before_destroy.#", Equals("1")),
					Attribute("before_destroy.0", Equals("echo 'before_destroy'")),
					Attribute("before_init.#", Equals("2")),
					Attribute("before_init.0", Equals("terraform fmt -check")),
					Attribute("before_init.1", Equals("tflint")),
					Attribute("before_perform.#", Equals("1")),
					Attribute("before_perform.0", Equals("echo 'before_perform'")),
					Attribute("before_plan.#", Equals("1")),
					Attribute("before_plan.0", Equals("echo 'before_plan'")),
					Attribute("branch", Equals("master")),
					SetEquals("labels", "one", "two"),
					Attribute("name", StartsWith("Provider test stack")),
					Attribute("project_root", Equals("root")),
					Attribute("repository", Equals("demo")),
					Attribute("runner_image", Equals("custom_image:runner")),
					Attribute("cloudformation.0.entry_template_file", Equals("main.yaml")),
					Attribute("cloudformation.0.region", Equals("eu-central-1")),
					Attribute("cloudformation.0.template_bucket", Equals("s3://bucket")),
					Attribute("cloudformation.0.stack_name", Equals("maincf")),
					Attribute("ansible.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("kubernetes.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with GitHub and Kubernetes", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`resource "spacelift_stack" "test" {
					after_apply    = ["ls -la", "rm -rf /"]
					after_destroy  = ["echo 'after_destroy'"]
					after_init     = ["terraform fmt -check", "tflint"]
					after_perform  = ["echo 'after_perform'"]
					after_plan     = ["echo 'after_plan'"]
					autodeploy     = true
					autoretry      = false
					before_apply   = ["ls -la", "rm -rf /"]
					before_destroy = ["echo 'before_destroy'"]
					before_init    = ["terraform fmt -check", "tflint"]
					before_perform = ["echo 'before_perform'"]
					before_plan    = ["echo 'before_plan'"]
					branch         = "master"
					labels         = ["one", "two"]
					name           = "Provider test stack %s"
					project_root   = "root"
					repository     = "demo"
					runner_image   = "custom_image:runner"
					kubernetes {
						namespace = "myapp-prod"
					}
				}`, randomID),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),
					Attribute("after_apply.#", Equals("2")),
					Attribute("after_apply.0", Equals("ls -la")),
					Attribute("after_apply.1", Equals("rm -rf /")),
					Attribute("after_destroy.#", Equals("1")),
					Attribute("after_destroy.0", Equals("echo 'after_destroy'")),
					Attribute("after_init.#", Equals("2")),
					Attribute("after_init.0", Equals("terraform fmt -check")),
					Attribute("after_init.1", Equals("tflint")),
					Attribute("after_perform.#", Equals("1")),
					Attribute("after_perform.0", Equals("echo 'after_perform'")),
					Attribute("after_plan.#", Equals("1")),
					Attribute("after_plan.0", Equals("echo 'after_plan'")),
					Attribute("autodeploy", Equals("true")),
					Attribute("autoretry", Equals("false")),
					Attribute("before_apply.#", Equals("2")),
					Attribute("before_apply.0", Equals("ls -la")),
					Attribute("before_apply.1", Equals("rm -rf /")),
					Attribute("before_destroy.#", Equals("1")),
					Attribute("before_destroy.0", Equals("echo 'before_destroy'")),
					Attribute("before_init.#", Equals("2")),
					Attribute("before_init.0", Equals("terraform fmt -check")),
					Attribute("before_init.1", Equals("tflint")),
					Attribute("before_perform.#", Equals("1")),
					Attribute("before_perform.0", Equals("echo 'before_perform'")),
					Attribute("before_plan.#", Equals("1")),
					Attribute("before_plan.0", Equals("echo 'before_plan'")),
					Attribute("branch", Equals("master")),
					SetEquals("labels", "one", "two"),
					Attribute("name", StartsWith("Provider test stack")),
					Attribute("project_root", Equals("root")),
					Attribute("repository", Equals("demo")),
					Attribute("runner_image", Equals("custom_image:runner")),
					Attribute("kubernetes.0.namespace", Equals("myapp-prod")),
					Attribute("kubernetes.0.kubectl_version", IsNotEmpty()),
					Attribute("kubernetes.0.kubernetes_workflow_tool", Equals("KUBERNETES")),
					Attribute("ansible.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
					Attribute("cloudformation.#", Equals("0")),
				),
			},
		})
	})

	t.Run("with GitHub and Ansible", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`resource "spacelift_stack" "test" {
					after_apply    = ["ls -la", "rm -rf /"]
					after_destroy  = ["echo 'after_destroy'"]
					after_init     = ["terraform fmt -check", "tflint"]
					after_perform  = ["echo 'after_perform'"]
					after_plan     = ["echo 'after_plan'"]
					autodeploy     = true
					autoretry      = false
					before_apply   = ["ls -la", "rm -rf /"]
					before_destroy = ["echo 'before_destroy'"]
					before_init    = ["terraform fmt -check", "tflint"]
					before_perform = ["echo 'before_perform'"]
					before_plan    = ["echo 'before_plan'"]
					branch         = "master"
					labels         = ["one", "two"]
					name           = "Provider test stack %s"
					project_root   = "root"
					repository     = "demo"
					runner_image   = "custom_image:runner"
					ansible {
						playbook = "main.yml"
					}
				}`, randomID),
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("provider-test-stack")),
					Attribute("after_apply.#", Equals("2")),
					Attribute("after_apply.0", Equals("ls -la")),
					Attribute("after_apply.1", Equals("rm -rf /")),
					Attribute("after_destroy.#", Equals("1")),
					Attribute("after_destroy.0", Equals("echo 'after_destroy'")),
					Attribute("after_init.#", Equals("2")),
					Attribute("after_init.0", Equals("terraform fmt -check")),
					Attribute("after_init.1", Equals("tflint")),
					Attribute("after_perform.#", Equals("1")),
					Attribute("after_perform.0", Equals("echo 'after_perform'")),
					Attribute("after_plan.#", Equals("1")),
					Attribute("after_plan.0", Equals("echo 'after_plan'")),
					Attribute("autodeploy", Equals("true")),
					Attribute("autoretry", Equals("false")),
					Attribute("before_apply.#", Equals("2")),
					Attribute("before_apply.0", Equals("ls -la")),
					Attribute("before_apply.1", Equals("rm -rf /")),
					Attribute("before_destroy.#", Equals("1")),
					Attribute("before_destroy.0", Equals("echo 'before_destroy'")),
					Attribute("before_init.#", Equals("2")),
					Attribute("before_init.0", Equals("terraform fmt -check")),
					Attribute("before_init.1", Equals("tflint")),
					Attribute("before_perform.#", Equals("1")),
					Attribute("before_perform.0", Equals("echo 'before_perform'")),
					Attribute("before_plan.#", Equals("1")),
					Attribute("before_plan.0", Equals("echo 'before_plan'")),
					Attribute("branch", Equals("master")),
					SetEquals("labels", "one", "two"),
					Attribute("name", StartsWith("Provider test stack")),
					Attribute("project_root", Equals("root")),
					Attribute("repository", Equals("demo")),
					Attribute("runner_image", Equals("custom_image:runner")),
					Attribute("ansible.0.playbook", Equals("main.yml")),
					Attribute("cloudformation.#", Equals("0")),
					Attribute("kubernetes.#", Equals("0")),
					Attribute("pulumi.#", Equals("0")),
				),
			},
		})
	})

	t.Run("unsetting fields", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		before := fmt.Sprintf(`
			resource "spacelift_stack" "test" {
				after_apply         = ["ls -la", "rm -rf /"]
				after_destroy       = ["echo 'after_destroy'"]
				after_init          = ["terraform fmt -check", "tflint"]
				after_perform       = ["echo 'after_perform'"]
				after_plan          = ["echo 'after_plan'"]
				autodeploy          = true
				before_apply        = ["ls -la", "rm -rf /"]
				before_destroy      = ["echo 'before_destroy'"]
				before_init         = ["terraform fmt -check", "tflint"]
				before_perform      = ["echo 'before_perform'"]
				before_plan         = ["echo 'before_plan'"]
				branch              = "master"
				description         = "bacon"
				labels              = ["one", "two"]
				name                = "Provider test stack %s"
				project_root        = "root"
				repository          = "demo"
				runner_image        = "custom_image:runner"
				terraform_version   = "0.12.5"
				terraform_workspace = "bacon"
			}
		`, randomID)

		after := fmt.Sprintf(`
			resource "spacelift_stack" "test" {
				branch         = "master"
				name           = "Provider test stack %s"
				repository     = "demo"
			}
		`, randomID)

		testSteps(t, []resource.TestStep{
			{
				Config: before,
				Check: Resource(
					resourceName,
					Attribute("after_apply.#", Equals("2")),
					Attribute("after_destroy.#", Equals("1")),
					Attribute("after_init.#", Equals("2")),
					Attribute("after_perform.#", Equals("1")),
					Attribute("after_plan.#", Equals("1")),
					Attribute("autodeploy", Equals("true")),
					Attribute("before_apply.#", Equals("2")),
					Attribute("before_destroy.#", Equals("1")),
					Attribute("before_init.#", Equals("2")),
					Attribute("before_perform.#", Equals("1")),
					Attribute("before_plan.#", Equals("1")),
					Attribute("description", Equals("bacon")),
					SetEquals("labels", "one", "two"),
					Attribute("project_root", Equals("root")),
					Attribute("runner_image", Equals("custom_image:runner")),
					Attribute("terraform_version", Equals("0.12.5")),
					Attribute("terraform_workspace", Equals("bacon")),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"prevent_changes_when_locked"},
			},
			{
				Config: after,
				Check: Resource(
					resourceName,
					Attribute("after_apply.#", Equals("0")),
					Attribute("after_destroy.#", Equals("0")),
					Attribute("after_init.#", Equals("0")),
					Attribute("after_perform.#", Equals("0")),
					Attribute("after_plan.#", Equals("0")),
					Attribute("autodeploy", Equals("false")),
					Attribute("before_apply.#", Equals("0")),
					Attribute("before_destroy.#", Equals("0")),
					Attribute("before_init.#", Equals("0")),
					Attribute("before_perform.#", Equals("0")),
					Attribute("before_plan.#", Equals("0")),
					Attribute("description", IsEmpty()),
					Attribute("labels.#", Equals("0")),
					Attribute("project_root", IsEmpty()),
					Attribute("runner_image", IsEmpty()),
					Attribute("terraform_version", IsEmpty()),
					Attribute("terraform_workspace", IsEmpty()),
				),
			},
		})
	})

	t.Run("can remove all labels", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`resource "spacelift_stack" "test" {
					name                  = "Provider test stack %s"
					branch                = "master"
					labels                = ["one", "two"]
					repository            = "demo"
				}`, randomID),
				Check: Resource(
					"spacelift_stack.test",
					SetEquals("labels", "one", "two"),
				),
			},
			{
				Config: fmt.Sprintf(`resource "spacelift_stack" "test" {
					name                  = "labelled-module-%s"
					branch                = "master"
					labels                = []
					repository            = "terraform-bacon-tasty"
				}`, randomID),
				Check: Resource(
					"spacelift_stack.test",
					SetEquals("labels"),
				),
			},
		})
	})

	t.Run("can set false to enabling sensitive output", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`resource "spacelift_stack" "test" {
					name                  			= "Provider test stack %s"
					branch                			= "master"
					labels                			= ["one", "two"]
					repository            			= "demo"
					enable_sensitive_outputs_upload  = false
				}`, randomID),
				Check: Resource(
					"spacelift_stack.test",
					Attribute("enable_sensitive_outputs_upload", Equals("false")),
				),
			},
		})
	})

	t.Run("importing non-existent resource", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		stackID := fmt.Sprintf("non-existent-stack-%s", resourceName)

		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch                = "master"
					name                  = "Provider test stack %s"
					project_root          = "root"
					repository            = "demo"
				}
			`, randomID),
				ImportState:   true,
				ResourceName:  "spacelift_stack.test",
				ImportStateId: stackID,
				ExpectError:   regexp.MustCompile(fmt.Sprintf(`stack with ID %q does not exist \(or you may not have access to it\)`, stackID)),
			},
		})
	})

	t.Run("with terraform_workflow_tool", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		testSteps(t, []resource.TestStep{
			// Check that the tool defaults correctly
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "terraform_workflow_tool" {
					branch                  = "master"
					name                    = "Provider test stack workflow_tool default %s"
					project_root            = "root"
					repository              = "demo"
				}
			`, randomID),
				Check: Resource(
					"spacelift_stack.terraform_workflow_tool",
					Attribute("terraform_workflow_tool", Equals("TERRAFORM_FOSS")),
				),
			},
			// Check we can update it to a different tool
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "terraform_workflow_tool" {
					branch                  = "master"
					name                    = "Provider test stack workflow_tool default %s"
					project_root            = "root"
					repository              = "demo"
					terraform_workflow_tool = "CUSTOM"
				}
			`, randomID),
				Check: Resource(
					"spacelift_stack.terraform_workflow_tool",
					Attribute("terraform_workflow_tool", Equals("CUSTOM")),
				),
			},
			// Check we can create an OPEN_TOFU stack
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "terraform_workflow_tool_open_tofu" {
					branch                  = "master"
					name                    = "Provider test stack workflow_tool OPEN_TOFU %s"
					project_root            = "root"
					repository              = "demo"
					terraform_workflow_tool = "OPEN_TOFU"
				}
			`, randomID),
				Check: Resource(
					"spacelift_stack.terraform_workflow_tool_open_tofu",
					Attribute("terraform_workflow_tool", Equals("OPEN_TOFU")),
				),
			},
			// Check we can create a TERRAFORM_FOSS stack
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "terraform_workflow_tool_foss" {
					branch                  = "master"
					name                    = "Provider test stack workflow_tool TERRAFORM_FOSS %s"
					project_root            = "root"
					repository              = "demo"
					terraform_workflow_tool = "TERRAFORM_FOSS"
				}
			`, randomID),
				Check: Resource(
					"spacelift_stack.terraform_workflow_tool_foss",
					Attribute("terraform_workflow_tool", Equals("TERRAFORM_FOSS")),
				),
			},
			// Check we can create a CUSTOM stack
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "terraform_workflow_tool_custom" {
					branch                  = "master"
					name                    = "Provider test stack workflow_tool CUSTOM %s"
					project_root            = "root"
					repository              = "demo"
					terraform_workflow_tool = "CUSTOM"
				}
			`, randomID),
				Check: Resource(
					"spacelift_stack.terraform_workflow_tool_custom",
					Attribute("terraform_workflow_tool", Equals("CUSTOM")),
				),
			},
			// Check to change from TERRAFORM_FOSS to CUSTOM with a specific version
			// Actually, we don't need to specify the version, but when we don't do it, it will be
			// evaluated on the first run. So, it's simpler just to specify a version for that test case.
			{
				Config: fmt.Sprintf(`
					resource "spacelift_stack" "terraform_workflow_tool_custom_with_run" {
						branch                  = "master"
						name                    = "Provider test stack workflow_tool with run %s"
						project_root            = "root"
						repository              = "demo"
						terraform_workflow_tool = "TERRAFORM_FOSS"
						terraform_version       = "1.5.7"
						autodeploy              = true
					}
				`, randomID),
				Check: Resource(
					"spacelift_stack.terraform_workflow_tool_custom_with_run",
					Attribute("terraform_workflow_tool", Equals("TERRAFORM_FOSS")),
				),
			},
			{
				Config: fmt.Sprintf(`
					resource "spacelift_stack" "terraform_workflow_tool_custom_with_run" {
						branch                  = "master"
						name                    = "Provider test stack workflow_tool with run %s"
						project_root            = "root"
						repository              = "demo"
						terraform_workflow_tool = "CUSTOM"
						terraform_version       = ""
						autodeploy              = true
					}
				`, randomID),
				Check: Resource(
					"spacelift_stack.terraform_workflow_tool_custom_with_run",
					Attribute("terraform_workflow_tool", Equals("CUSTOM")),
				),
			},
		})
	})

	t.Run("can change TERRAFORM_FOSS to CUSTOM and unset terraform_version", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`
					resource "spacelift_stack" "terraform_workflow_tool_custom_unset_version" {
						branch                  = "master"
						name                    = "Provider test stack workflow_tool unset version %s"
						project_root            = "root"
						repository              = "demo"
						terraform_workflow_tool = "TERRAFORM_FOSS"
						terraform_version       = "1.5.7"
						autodeploy              = true
					}
				`, randomID),
				Check: Resource(
					"spacelift_stack.terraform_workflow_tool_custom_unset_version",
					Attribute("terraform_workflow_tool", Equals("TERRAFORM_FOSS")),
					Attribute("terraform_version", Equals("1.5.7")),
				),
			},
			{
				Config: fmt.Sprintf(`
					resource "spacelift_stack" "terraform_workflow_tool_custom_unset_version" {
						branch                  = "master"
						name                    = "Provider test stack workflow_tool unset version %s"
						project_root            = "root"
						repository              = "demo"
						terraform_workflow_tool = "CUSTOM"
						autodeploy              = true
					}
				`, randomID),
				Check: Resource(
					"spacelift_stack.terraform_workflow_tool_custom_unset_version",
					Attribute("terraform_workflow_tool", Equals("CUSTOM")),
					Attribute("terraform_version", IsEmpty()),
				),
			},
			{
				Config: fmt.Sprintf(`
					resource "spacelift_stack" "terraform_workflow_tool_custom_unset_version" {
						branch                  = "master"
						name                    = "Provider test stack workflow_tool unset version %s"
						project_root            = "root"
						repository              = "demo"
						terraform_workflow_tool = "CUSTOM"
						labels                  = ["one", "two"]
						autodeploy              = true
					}
				`, randomID),
				Check: Resource(
					"spacelift_stack.terraform_workflow_tool_custom_unset_version",
					Attribute("terraform_workflow_tool", Equals("CUSTOM")),
					Attribute("terraform_version", IsEmpty()),
					SetEquals("labels", "one", "two"),
				),
			},
		})
	})

	t.Run("with import_state", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		testSteps(t, []resource.TestStep{
			{
				Config: fmt.Sprintf(`
				resource "spacelift_stack" "state_import" {
					branch                  = "master"
					name                    = "Provider test stack workflow_tool default %s"
					project_root            = "root"
					repository              = "demo"
					import_state            = "{}"
				}
			`, randomID),
				Check: Resource(
					"spacelift_stack.state_import",
					Attribute("import_state", Equals("")),
				),
			},
		})
	})

	t.Run("vendor migration roundtrip Terraform to Terragrunt and back", func(t *testing.T) {
		name := "vendor-migration-roundtrip-" + acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		config := func(vendorConfig string) string {
			return fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch         = "master"
					name           = "%s"
					project_root   = "root"
					repository     = "demo"
					manage_state   = false
					%s
				}
			`, name, vendorConfig)
		}

		var stackID string

		testSteps(t, []resource.TestStep{
			{
				// Step 1: Create as a plain Terraform stack, without the "terragrunt" label
				Config: config(`
					terraform_version = "1.5.7"
				`),
				Check: resource.ComposeTestCheckFunc(
					Resource(
						resourceName,
						Attribute("terraform_version", Equals("1.5.7")),
						AttributeNotPresent("labels.#"),
						Attribute("terragrunt.#", Equals("0")),
					),
					func(s *tftest.State) error {
						stackID = s.RootModule().Resources[resourceName].Primary.ID
						return nil
					},
				),
			},
			{
				// Step 2: Migrate to Terragrunt — must be update, not recreate
				Config: config(`
					terragrunt {
						terragrunt_version = "0.67.16"
						tool               = "TERRAFORM_FOSS"
					}
				`),
				Check: resource.ComposeTestCheckFunc(
					Resource(
						resourceName,
						Attribute("terragrunt.#", Equals("1")),
						Attribute("terragrunt.0.terragrunt_version", Equals("0.67.16")),
						Attribute("terragrunt.0.tool", Equals("TERRAFORM_FOSS")),
					),
					func(s *tftest.State) error {
						if id := s.RootModule().Resources[resourceName].Primary.ID; id != stackID {
							return fmt.Errorf("stack was recreated (ID changed from %s to %s), expected in-place update", stackID, id)
						}
						return nil
					},
				),
			},
			{
				// Step 3: Migrate back to Terraform — must be update, not recreate
				Config: config(`
					labels            = ["terragrunt"]
					terraform_version = "1.5.7"
				`),
				Check: resource.ComposeTestCheckFunc(
					Resource(
						resourceName,
						Attribute("terraform_version", Equals("1.5.7")),
						SetContains("labels", "terragrunt"),
						Attribute("terragrunt.#", Equals("0")),
					),
					func(s *tftest.State) error {
						if id := s.RootModule().Resources[resourceName].Primary.ID; id != stackID {
							return fmt.Errorf("stack was recreated (ID changed from %s to %s), expected in-place update", stackID, id)
						}
						return nil
					},
				),
			},
		})
	})

	t.Run("failed vendor migration Terraform to Terragrunt keeps the old vendor", func(t *testing.T) {
		name := "vendor-migration-failed-" + acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		randomIDwp := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		config := func(vendorConfig string) string {
			return fmt.Sprintf(`
				resource "spacelift_worker_pool" "test" {
					name        = "Let's create a dummy worker pool to avoid running the job %s"
				}

				resource "spacelift_stack" "test" {
					branch         = "master"
					name           = "%s"
					project_root   = "root"
					repository     = "demo"
					manage_state   = false
					worker_pool_id = spacelift_worker_pool.test.id
					%s
				}

				resource "spacelift_run" "test" {
					stack_id = spacelift_stack.test.id

					keepers = { "bacon" = "tasty" }
				}
			`, randomIDwp, name, vendorConfig)
		}

		testSteps(t, []resource.TestStep{
			{
				// Step 1: Create as a plain Terraform stack with a run that stays queued
				Config: config(`
					terraform_version = "1.5.7"
				`),
				Check: resource.ComposeTestCheckFunc(
					Resource(
						resourceName,
						Attribute("terraform_version", Equals("1.5.7")),
						Attribute("terragrunt.#", Equals("0")),
					),
				),
			},
			{
				// Step 2: Migrate to Terragrunt — the backend refuses it because of the active run
				Config: config(`
					terragrunt {
						terragrunt_version = "0.67.16"
						tool               = "TERRAFORM_FOSS"
					}
				`),
				ExpectError: regexp.MustCompile(`could not migrate stack vendor: cannot migrate stack with \d+ active run`),
			},
			{
				// Step 3: Retry the migration — must call stackMigrateVendor again, not stackUpdate
				Config: config(`
					terragrunt {
						terragrunt_version = "0.67.16"
						tool               = "TERRAFORM_FOSS"
					}
				`),
				ExpectError: regexp.MustCompile(`could not migrate stack vendor: cannot migrate stack with \d+ active run`),
			},
			{
				// Step 4: Go back to the Terraform config — must give an empty plan
				Config: config(`
					terraform_version = "1.5.7"
				`),
				PlanOnly: true,
			},
		})
	})

	t.Run("vendor migration Terraform to OpenTofu keeps the stack and its settings", func(t *testing.T) {
		name := "vendor-migration-opentofu-" + acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		config := func(description, vendorConfig string) string {
			return fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					description  = "%s"
					name         = "%s"
					project_root = "root"
					repository   = "demo"
					manage_state = true
					%s
				}
			`, description, name, vendorConfig)
		}

		migrated := config("after", `
			opentofu {
				version                = "~> 1.13.0"
				workspace              = "my-workspace"
				use_smart_sanitization = false
				external_state_access  = true
			}
		`)

		var stackID string

		testSteps(t, []resource.TestStep{
			{
				Config: config("before", `
					terraform_workflow_tool         = "OPEN_TOFU"
					terraform_version               = "~> 1.13.0"
					terraform_workspace             = "my-workspace"
					terraform_smart_sanitization    = false
					terraform_external_state_access = true
				`),
				Check: resource.ComposeTestCheckFunc(
					Resource(resourceName, Attribute("opentofu.#", Equals("0"))),
					func(s *tftest.State) error {
						stackID = s.RootModule().Resources[resourceName].Primary.ID
						return nil
					},
				),
			},
			{
				// The migration and the other changes go through in one apply.
				Config: migrated,
				Check: resource.ComposeTestCheckFunc(
					Resource(
						resourceName,
						Attribute("description", Equals("after")),
						Attribute("opentofu.0.version", Equals("~> 1.13.0")),
						Attribute("opentofu.0.workspace", Equals("my-workspace")),
						Attribute("opentofu.0.use_smart_sanitization", Equals("false")),
						Attribute("opentofu.0.external_state_access", Equals("true")),
					),
					func(s *tftest.State) error {
						if id := s.RootModule().Resources[resourceName].Primary.ID; id != stackID {
							return fmt.Errorf("stack was recreated (ID changed from %s to %s), expected in-place update", stackID, id)
						}
						return nil
					},
				),
			},
			{Config: migrated, PlanOnly: true},
		})
	})

	t.Run("vendor migration Terraform to OpenTofu applies the opentofu block defaults", func(t *testing.T) {
		name := "vendor-migration-opentofu-" + acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		config := func(vendorConfig string) string {
			return fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					name         = "%s"
					project_root = "root"
					repository   = "demo"
					%s
				}
			`, name, vendorConfig)
		}

		testSteps(t, []resource.TestStep{
			{
				Config: config(`
					terraform_workflow_tool      = "OPEN_TOFU"
					terraform_smart_sanitization = false
				`),
			},
			{
				// The migration keeps use_smart_sanitization = false, and the
				// update after it sends the block default, true.
				Config: config(`opentofu {}`),
				Check:  Resource(resourceName, Attribute("opentofu.0.use_smart_sanitization", Equals("true"))),
			},
			{Config: config(`opentofu {}`), PlanOnly: true},
		})
	})

	t.Run("vendor migration Terraform to OpenTofu skips a stack migrated outside Terraform", func(t *testing.T) {
		name := "vendor-migration-opentofu-" + acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		config := func(vendorConfig string) string {
			return fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					name         = "%s"
					project_root = "root"
					repository   = "demo"
					%s
				}
			`, name, vendorConfig)
		}

		legacy := config(`
			terraform_workflow_tool = "OPEN_TOFU"
			terraform_version       = "~> 1.13.0"
		`)

		var stackID string

		testSteps(t, []resource.TestStep{
			{
				Config: legacy,
				Check: func(s *tftest.State) error {
					stackID = s.RootModule().Resources[resourceName].Primary.ID
					return nil
				},
			},
			{
				// Migrate the way the dashboard does. The legacy config still
				// plans clean.
				PreConfig: func() {
					if err := migrateStackToOpenTofu(t.Context(), testClient(t), stackID); err != nil {
						t.Fatal(err)
					}
				},
				Config:   legacy,
				PlanOnly: true,
			},
			{
				// The stack is already native, so the update does not migrate it.
				Config: config(`opentofu { version = "~> 1.13.0" }`),
				Check:  Resource(resourceName, Attribute("opentofu.0.version", Equals("~> 1.13.0"))),
			},
		})
	})

	t.Run("vendor migration Terraform to OpenTofu rejects a stack without the OPEN_TOFU workflow tool", func(t *testing.T) {
		name := "vendor-migration-opentofu-" + acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		config := func(vendorConfig string) string {
			return fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					name         = "%s"
					project_root = "root"
					repository   = "demo"
					%s
				}
			`, name, vendorConfig)
		}

		testSteps(t, []resource.TestStep{
			{Config: config(`terraform_workflow_tool = "CUSTOM"`)},
			{
				Config:      config(`opentofu {}`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`only stacks with the OPEN_TOFU workflow tool can migrate`),
			},
		})
	})

	t.Run("vendor migration Terraform to OpenTofu stops when the stack has an active run", func(t *testing.T) {
		name := "vendor-migration-opentofu-" + acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		config := func(vendorConfig string) string {
			return fmt.Sprintf(`
				resource "spacelift_worker_pool" "test" {
					name = "Let's create a dummy worker pool to avoid running the job %s"
				}

				resource "spacelift_stack" "test" {
					branch         = "master"
					name           = "%s"
					project_root   = "root"
					repository     = "demo"
					worker_pool_id = spacelift_worker_pool.test.id
					%s
				}

				resource "spacelift_run" "test" {
					stack_id = spacelift_stack.test.id

					keepers = { "bacon" = "tasty" }
				}
			`, name, name, vendorConfig)
		}

		legacy := config(`
			terraform_workflow_tool = "OPEN_TOFU"
			terraform_version       = "~> 1.13.0"
		`)

		testSteps(t, []resource.TestStep{
			{Config: legacy},
			{
				Config:      config(`opentofu { version = "~> 1.13.0" }`),
				ExpectError: regexp.MustCompile(`could not migrate stack vendor: the stack has 1 active run`),
			},
			{
				// The stack is still a Terraform stack.
				Config:   legacy,
				PlanOnly: true,
			},
		})
	})

	t.Run("vendor change from Ansible to OpenTofu is left to the API", func(t *testing.T) {
		name := "vendor-change-opentofu-" + acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		config := func(vendorConfig string) string {
			return fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					branch       = "master"
					name         = "%s"
					project_root = "root"
					repository   = "demo"
					%s
				}
			`, name, vendorConfig)
		}

		testSteps(t, []resource.TestStep{
			{Config: config(`ansible { playbook = "main.yml" }`)},
			{
				Config:      config(`opentofu {}`),
				ExpectError: regexp.MustCompile(`stack vendor cannot be changed`),
			},
		})
	})
}

// getConfig returns a stack config with injected vendor config
func getConfig(vendorConfig string) string {
	randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
	return fmt.Sprintf(`
				resource "spacelift_stack" "test" {
					after_apply    = ["ls -la", "rm -rf /"]
					after_destroy  = ["echo 'after_destroy'"]
					after_init     = ["terraform fmt -check", "tflint"]
					after_perform  = ["echo 'after_perform'"]
					after_plan     = ["echo 'after_plan'"]
					autodeploy     = true
					autoretry      = false
					before_apply   = ["ls -la", "rm -rf /"]
					before_destroy = ["echo 'before_destroy'"]
					before_init    = ["terraform fmt -check", "tflint"]
					before_perform = ["echo 'before_perform'"]
					before_plan    = ["echo 'before_plan'"]
					branch         = "master"
					labels         = ["one", "two"]
					name           = "Provider test stack %s"
					project_root   = "root"
					repository     = "demo"
					runner_image   = "custom_image:runner"
					%s
				}
			`, randomID, vendorConfig)
}

func TestStackResourceInSpaceDestroy(t *testing.T) {
	t.Parallel()

	const resourceName = "spacelift_stack.test"

	t.Run("stack in a managed space destroys in order", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := fmt.Sprintf(`
			resource "spacelift_space" "test" {
				name             = "Stack space %s"
				parent_space_id  = "root"
				inherit_entities = true
			}

			resource "spacelift_stack" "test" {
				branch     = "master"
				repository = "demo"
				name       = "Stack in space %s"
				space_id   = spacelift_space.test.id
			}
		`, randomID, randomID)

		testSteps(t, []resource.TestStep{
			{
				Config: config,
				Check: Resource(
					resourceName,
					Attribute("id", StartsWith("stack-in-space-")),
					Attribute("space_id", StartsWith("stack-space-")),
				),
			},
		})
	})
}

func TestStackUpdateReadsStackAfterFailedMutation(t *testing.T) {
	t.Parallel()

	const (
		migrateError  = "could not migrate stack vendor: cannot apply the change"
		updateError   = "could not update stack: cannot apply the change"
		mutationBody  = `{"errors":[{"message":"cannot apply the change"}]}`
		readErrorBody = `{"errors":[{"message":"service unavailable"}]}`
		missingBody   = `{"data":{"stack":null}}`
		terraformBody = `{"data":{"stack":{"id":"stack-id","description":"backend","integrations":{},"vendorConfig":{"__typename":"StackConfigVendorTerraform"}}}}`
	)

	migrationDiff := map[string]*terraform.ResourceAttrDiff{
		"terragrunt.#":                    {Old: "0", New: "1"},
		"terragrunt.0.terragrunt_version": {Old: "", New: "0.67.16"},
	}
	descriptionDiff := map[string]*terraform.ResourceAttrDiff{
		"description": {Old: "old", New: "new"},
	}
	vendorChangeDiff := map[string]*terraform.ResourceAttrDiff{
		"ansible.#":          {Old: "0", New: "1"},
		"ansible.0.playbook": {Old: "", New: "main.yml"},
	}

	cases := []struct {
		name      string
		diff      map[string]*terraform.ResourceAttrDiff
		body      string
		want      string
		wantState map[string]string
	}{
		{
			name:      "migration fails and read succeeds",
			diff:      migrationDiff,
			body:      terraformBody,
			want:      migrateError,
			wantState: map[string]string{"id": "stack-id", "description": "backend", "ansible.#": "0", "terragrunt.#": "0"},
		},
		{
			name:      "migration fails and read fails",
			diff:      migrationDiff,
			body:      readErrorBody,
			want:      migrateError,
			wantState: map[string]string{"id": "stack-id", "description": "old", "ansible.#": "0", "terragrunt.#": "0"},
		},
		{
			name:      "migration fails and read finds no stack",
			diff:      migrationDiff,
			body:      missingBody,
			want:      migrateError,
			wantState: map[string]string{"id": "stack-id", "description": "old", "ansible.#": "0", "terragrunt.#": "0"},
		},
		{
			name:      "update fails and read succeeds",
			diff:      descriptionDiff,
			body:      terraformBody,
			want:      updateError,
			wantState: map[string]string{"id": "stack-id", "description": "backend", "ansible.#": "0", "terragrunt.#": "0"},
		},
		{
			name:      "update fails and read fails",
			diff:      descriptionDiff,
			body:      readErrorBody,
			want:      updateError,
			wantState: map[string]string{"id": "stack-id", "description": "old", "ansible.#": "0", "terragrunt.#": "0"},
		},
		{
			name:      "update fails and read finds no stack",
			diff:      descriptionDiff,
			body:      missingBody,
			want:      updateError,
			wantState: map[string]string{"id": "stack-id", "description": "old", "ansible.#": "0", "terragrunt.#": "0"},
		},
		{
			name:      "vendor change fails and read succeeds",
			diff:      vendorChangeDiff,
			body:      terraformBody,
			want:      updateError,
			wantState: map[string]string{"id": "stack-id", "description": "backend", "ansible.#": "0", "terragrunt.#": "0"},
		},
		{
			name:      "vendor change fails and read fails",
			diff:      vendorChangeDiff,
			body:      readErrorBody,
			want:      updateError,
			wantState: map[string]string{"id": "stack-id", "description": "old", "ansible.#": "0", "terragrunt.#": "0"},
		},
		{
			name:      "vendor change fails and read finds no stack",
			diff:      vendorChangeDiff,
			body:      missingBody,
			want:      updateError,
			wantState: map[string]string{"id": "stack-id", "description": "old", "ansible.#": "0", "terragrunt.#": "0"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Header.Get("Spacelift-GraphQL-Mutation") != "" {
					_, _ = w.Write([]byte(mutationBody))
					return
				}
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(server.Close)

			state := &terraform.InstanceState{
				ID:         "stack-id",
				Attributes: map[string]string{"id": "stack-id", "description": "old", "ansible.#": "0", "terragrunt.#": "0"},
			}

			// Apply, not resourceStackUpdate: only Apply builds the new state,
			// which is where d.Partial takes effect.
			newState, diags := resourceStack().Apply(
				t.Context(),
				state,
				&terraform.InstanceDiff{Attributes: tc.diff, RawConfig: emptyStackConfig()},
				internal.NewClient(server.URL, "token", nil, nil),
			)
			if !diags.HasError() {
				t.Fatal("expected an error")
			}
			if diags[0].Summary != tc.want {
				t.Fatalf("got %q, want %q", diags[0].Summary, tc.want)
			}
			if newState == nil {
				t.Fatal("the stack was removed from state")
			}
			for key, want := range tc.wantState {
				if got := newState.Attributes[key]; got != want {
					t.Fatalf("got %s = %q, want %q", key, got, want)
				}
			}
		})
	}
}

// testClient builds an API client from the provider settings in the
// environment, to change resources outside Terraform.
func testClient(t *testing.T) *internal.Client {
	t.Helper()

	provider := Provider("commit", "version")()
	if diags := provider.Configure(t.Context(), terraform.NewResourceConfigRaw(nil)); diags.HasError() {
		t.Fatalf("could not configure the provider: %v", diags)
	}

	return provider.Meta().(*internal.Client)
}

func TestMigrateStackToOpenTofu(t *testing.T) {
	// Not parallel: the poll interval is a package variable.
	openTofuMigrationPollInterval = time.Millisecond
	t.Cleanup(func() { openTofuMigrationPollInterval = 2 * time.Second })

	queueEntry := func(state, issues string) string {
		return `{"data":{"openTofuMigrationQueueSearch":{"edges":[{"node":{"state":"` + state + `","issues":[` + issues + `]}}]}}}`
	}

	// server answers openTofuMigrate with queued, and the queue queries with the
	// entries in order, repeating the last one. It records the mutation variables.
	server := func(t *testing.T, queued string, entries ...string) (*internal.Client, *[]map[string]any) {
		var mu sync.Mutex
		var mutations []map[string]any

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			defer mu.Unlock()

			w.Header().Set("Content-Type", "application/json")
			if r.Header.Get("Spacelift-GraphQL-Mutation") == "OpenTofuMigrate" {
				var body struct {
					Variables map[string]any `json:"variables"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("could not decode the request: %v", err)
				}
				mutations = append(mutations, body.Variables)
				_, _ = w.Write([]byte(`{"data":{"openTofuMigrate":{"queued":` + queued + `}}}`))
				return
			}

			_, _ = w.Write([]byte(entries[0]))
			if len(entries) > 1 {
				entries = entries[1:]
			}
		}))
		t.Cleanup(srv.Close)

		return internal.NewClient(srv.URL, "token", nil, nil), &mutations
	}

	t.Run("queues exactly one stack and waits until it is migrated", func(t *testing.T) {
		client, mutations := server(t, "1",
			queueEntry("TO_MIGRATE", ""),
			queueEntry("MIGRATED", ""),
		)

		if err := migrateStackToOpenTofu(t.Context(), client, "my-stack"); err != nil {
			t.Fatal(err)
		}

		if len(*mutations) != 1 {
			t.Fatalf("got %d openTofuMigrate calls, want 1", len(*mutations))
		}
		variables := (*mutations)[0]
		if variables["target"] != "OpenTofu" || variables["triggerRun"] != false {
			t.Fatalf("got target %v and triggerRun %v", variables["target"], variables["triggerRun"])
		}

		// Any other filter could migrate other stacks in the account.
		predicates, _ := variables["input"].(map[string]any)["predicates"].([]any)
		if got := fmt.Sprint(predicates); len(predicates) != 1 || !strings.Contains(got, "field:slug") || !strings.Contains(got, "stringEquals:[my-stack]") {
			t.Fatalf("got filter %s, want one exact match on the slug", got)
		}
	})

	t.Run("reports a stack that Spacelift did not queue", func(t *testing.T) {
		client, _ := server(t, "0", queueEntry("MIGRATED", ""))

		if err := migrateStackToOpenTofu(t.Context(), client, "my-stack"); err == nil || !strings.Contains(err.Error(), "did not queue") {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("reports a failed migration with its note", func(t *testing.T) {
		client, _ := server(t, "1", queueEntry("FAILED", `{"note":"something went wrong"}`))

		if err := migrateStackToOpenTofu(t.Context(), client, "my-stack"); err == nil || !strings.Contains(err.Error(), "something went wrong") {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("stops at once when the stack has active runs", func(t *testing.T) {
		client, _ := server(t, "1", queueEntry("TO_MIGRATE", `{"totalCount":2}`))

		if err := migrateStackToOpenTofu(t.Context(), client, "my-stack"); err == nil || !strings.Contains(err.Error(), "2 active run(s)") {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("stops waiting with the last state", func(t *testing.T) {
		client, _ := server(t, "1", queueEntry("TO_MIGRATE", ""))

		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()

		if err := migrateStackToOpenTofu(ctx, client, "my-stack"); err == nil || !strings.Contains(err.Error(), "last state: TO_MIGRATE") {
			t.Fatalf("got %v", err)
		}
	})
}

// emptyStackConfig returns a stack config with every attribute set to null.
func emptyStackConfig() cty.Value {
	attributes := map[string]cty.Value{}
	for name, attributeType := range resourceStack().CoreConfigSchema().ImpliedType().AttributeTypes() {
		attributes[name] = cty.NullVal(attributeType)
	}

	return cty.ObjectVal(attributes)
}

func TestStackReadClearsStaleVendorBlocks(t *testing.T) {
	t.Parallel()

	// The planned vendor blocks, see PopulateStack.
	plannedBlocks := map[string]map[string]any{
		"ansible":        {"playbook": "main.yml"},
		"cloudformation": {"region": "eu-west-1"},
		"kubernetes":     {"namespace": "default"},
		"opentofu":       {"version": "1.9.0"},
		"pulumi":         {"stack_name": "dev"},
		"terragrunt":     {"terragrunt_version": "0.67.16"},
	}

	cases := []struct {
		name   string
		vendor string
		block  string
	}{
		{name: "Ansible", vendor: structs.StackConfigVendorAnsible, block: "ansible"},
		{name: "CloudFormation", vendor: structs.StackConfigVendorCloudFormation, block: "cloudformation"},
		{name: "Kubernetes", vendor: structs.StackConfigVendorKubernetes, block: "kubernetes"},
		{name: "OpenTofu", vendor: structs.StackConfigVendorOpenTofu, block: "opentofu"},
		{name: "Pulumi", vendor: structs.StackConfigVendorPulumi, block: "pulumi"},
		{name: "Terraform", vendor: structs.StackConfigVendorTerraform},
		{name: "Terragrunt", vendor: structs.StackConfigVendorTerragrunt, block: "terragrunt"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprintf(w, `{"data":{"stack":{"id":"stack-id","integrations":{},"vendorConfig":{"__typename":%q}}}}`, tc.vendor)
			}))
			t.Cleanup(server.Close)

			d := resourceStack().Data(nil)
			d.SetId("stack-id")
			for block, planned := range plannedBlocks {
				if err := d.Set(block, []any{planned}); err != nil {
					t.Fatalf("could not set the planned %s block: %v", block, err)
				}
			}

			if diags := resourceStackRead(t.Context(), d, internal.NewClient(server.URL, "token", nil, nil)); diags.HasError() {
				t.Fatalf("could not read the stack: %v", diags)
			}
			for block := range plannedBlocks {
				want := 0
				if block == tc.block {
					want = 1
				}
				if got := len(d.Get(block).([]any)); got != want {
					t.Fatalf("got %d %s block(s), want %d", got, block, want)
				}
			}
		})
	}
}

// prevent_changes_when_locked is provider-only (the API never returns it), so
// stacks created before it existed have it as null in state. Read must persist
// the value so state is never null, otherwise an apply-time re-plan (for
// example with an unknown space_id) fails with "inconsistent final plan".
func TestStackReadPersistsPreventChangesWhenLocked(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		setPrior bool
		prior    bool
		want     string
	}{
		{name: "null in state defaults to false", want: "false"},
		{name: "false is kept", setPrior: true, prior: false, want: "false"},
		{name: "true is kept", setPrior: true, prior: true, want: "true"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprint(w, `{"data":{"stack":{"id":"stack-id","integrations":{},"vendorConfig":{"__typename":"StackConfigVendorTerraform"}}}}`)
			}))
			t.Cleanup(server.Close)

			d := resourceStack().Data(nil)
			d.SetId("stack-id")
			if tc.setPrior {
				if err := d.Set("prevent_changes_when_locked", tc.prior); err != nil {
					t.Fatalf("could not set prevent_changes_when_locked: %v", err)
				}
			}

			if diags := resourceStackRead(t.Context(), d, internal.NewClient(server.URL, "token", nil, nil)); diags.HasError() {
				t.Fatalf("could not read the stack: %v", diags)
			}

			if got := d.State().Attributes["prevent_changes_when_locked"]; got != tc.want {
				t.Fatalf("got prevent_changes_when_locked=%q in state, want %q", got, tc.want)
			}
		})
	}
}
