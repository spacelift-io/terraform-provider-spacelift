package structs

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/pkg/errors"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
)

// StackConfigVendorAnsible is a graphql union typename.
const StackConfigVendorAnsible = "StackConfigVendorAnsible" // #nosec G101 not a credential

// StackConfigVendorCloudFormation is a graphql union typename.
const StackConfigVendorCloudFormation = "StackConfigVendorCloudFormation"

// StackConfigVendorPulumi is a graphql union typename.
const StackConfigVendorPulumi = "StackConfigVendorPulumi"

// StackConfigVendorTerraform is a graphql union typename.
const StackConfigVendorTerraform = "StackConfigVendorTerraform"

// StackConfigVendorKubernetes is a graphql union typename.
const StackConfigVendorKubernetes = "StackConfigVendorKubernetes"

// StackConfigVendorOpenTofu is a graphql union typename.
const StackConfigVendorOpenTofu = "StackConfigVendorOpenTofu"

// StackConfigVendorTerragrunt is a graphql union typename.
const StackConfigVendorTerragrunt = "StackConfigVendorTerragrunt"

// stackVendorBlocks maps each vendor typename to its vendor block. The
// Terraform vendor has no block.
var stackVendorBlocks = map[string]string{
	StackConfigVendorAnsible:        "ansible",
	StackConfigVendorCloudFormation: "cloudformation",
	StackConfigVendorKubernetes:     "kubernetes",
	StackConfigVendorOpenTofu:       "opentofu",
	StackConfigVendorPulumi:         "pulumi",
	StackConfigVendorTerragrunt:     "terragrunt",
}

// Hooks represents the scripts run around each phase of a Stack.
type Hooks struct {
	AfterApply    []string `graphql:"afterApply"`
	AfterDestroy  []string `graphql:"afterDestroy"`
	AfterInit     []string `graphql:"afterInit"`
	AfterPerform  []string `graphql:"afterPerform"`
	AfterPlan     []string `graphql:"afterPlan"`
	AfterRun      []string `graphql:"afterRun"`
	BeforeApply   []string `graphql:"beforeApply"`
	BeforeDestroy []string `graphql:"beforeDestroy"`
	BeforeInit    []string `graphql:"beforeInit"`
	BeforePerform []string `graphql:"beforePerform"`
	BeforePlan    []string `graphql:"beforePlan"`
}

// Stack represents the Stack data relevant to the provider.
type Stack struct {
	ID                           string        `graphql:"id"`
	ULID                         string        `graphql:"ulid"`
	Administrative               bool          `graphql:"administrative"`
	Autodeploy                   bool          `graphql:"autodeploy"`
	Autoretry                    bool          `graphql:"autoretry"`
	Branch                       string        `graphql:"branch"`
	Deleting                     bool          `graphql:"deleting"`
	Description                  *string       `graphql:"description"`
	IsDisabled                   bool          `graphql:"isDisabled"`
	LockedAt                     *int          `graphql:"lockedAt"`
	LockedBy                     *string       `graphql:"lockedBy"`
	LockNote                     *string       `graphql:"lockNote"`
	GitHubActionDeploy           bool          `graphql:"githubActionDeploy"`
	Hooks                        Hooks         `graphql:"hooks"`
	Integrations                 *Integrations `graphql:"integrations"`
	Labels                       []string      `graphql:"labels"`
	LocalPreviewEnabled          bool          `graphql:"localPreviewEnabled"`
	EnableWellKnownSecretMasking bool          `graphql:"enableWellKnownSecretMasking"`
	EnableSensitiveOutputUpload  bool          `graphql:"enableSensitiveOutputUpload"`
	ManagesStateFile             bool          `graphql:"managesStateFile"`
	Name                         string        `graphql:"name"`
	Namespace                    string        `graphql:"namespace"`
	ProjectRoot                  *string       `graphql:"projectRoot"`
	AdditionalProjectGlobs       []string      `graphql:"additionalProjectGlobs"`
	GitSparseCheckoutPaths       []string      `graphql:"gitSparseCheckoutPaths"`
	ProtectFromDeletion          bool          `graphql:"protectFromDeletion"`
	Provider                     VCSProvider   `graphql:"provider"`
	Repository                   string        `graphql:"repository"`
	RepositoryURL                *string       `graphql:"repositoryURL"`
	RunnerImage                  *string       `graphql:"runnerImage"`
	Space                        string        `graphql:"space"`
	SpaceDetails                 Space         `graphql:"spaceDetails"`
	TerraformVersion             *string       `graphql:"terraformVersion"`
	VCSIntegration               *struct {
		ID        string `graphql:"id"`
		IsDefault bool   `graphql:"isDefault"`
	} `graphql:"vcsIntegration"`
	VendorConfig struct {
		Typename string `graphql:"__typename"`
		Ansible  struct {
			Playbook string `graphql:"playbook"`
		} `graphql:"... on StackConfigVendorAnsible"`
		CloudFormation struct {
			EntryTemplateName string `graphql:"entryTemplateFile"`
			Region            string `graphql:"region"`
			StackName         string `graphql:"stackName"`
			TemplateBucket    string `graphql:"templateBucket"`
		} `graphql:"... on StackConfigVendorCloudFormation"`
		Kubernetes struct {
			Namespace              string  `graphql:"namespace"`
			KubectlVersion         *string `graphql:"kubectlVersion"`
			KubernetesWorkflowTool *string `graphql:"kubernetesWorkflowTool"`
		} `graphql:"... on StackConfigVendorKubernetes"`
		OpenTofu struct {
			Concise                    bool    `graphql:"concise"`
			EnableCPUProfiling         bool    `graphql:"enableCPUProfiling"`
			ExternalStateAccessEnabled bool    `graphql:"externalStateAccessEnabled"`
			LockfileReadonly           bool    `graphql:"lockfileReadonly"`
			UseSmartSanitization       bool    `graphql:"useSmartSanitization"`
			Version                    *string `graphql:"version"`
			WorkflowTool               *string `graphql:"openTofuWorkflowTool:workflowTool"`
			Workspace                  *string `graphql:"workspace"`
		} `graphql:"... on StackConfigVendorOpenTofu"`
		Pulumi struct {
			LoginURL  string `graphql:"loginURL"`
			StackName string `graphql:"stackName"`
		} `graphql:"... on StackConfigVendorPulumi"`
		Terraform struct {
			UseSmartSanitization       bool    `graphql:"useSmartSanitization"`
			Version                    *string `graphql:"version"`
			WorkflowTool               *string `graphql:"workflowTool"`
			Workspace                  *string `graphql:"workspace"`
			ExternalStateAccessEnabled bool    `graphql:"externalStateAccessEnabled"`
		} `graphql:"... on StackConfigVendorTerraform"`
		Terragrunt struct {
			TerraformVersion                  *string `graphql:"terraformVersion"`
			TerragruntVersion                 *string `graphql:"terragruntVersion"`
			UseRunAll                         bool    `graphql:"useRunAll"`
			UseSmartSanitization              bool    `graphql:"useSmartSanitization"`
			UseStateManagement                bool    `graphql:"useStateManagement"`
			PrefixResourceNamesWithModuleName bool    `graphql:"prefixResourceNamesWithModuleName"`
			SkipReplanWhenRunAll              bool    `graphql:"skipReplanWhenRunAll"`
			SkipReplan                        bool    `graphql:"skipReplan"`
			Tool                              string  `graphql:"tool"`
		} `graphql:"... on StackConfigVendorTerragrunt"`
	} `graphql:"vendorConfig"`
	WorkerPool *struct {
		ID string `graphql:"id"`
	} `graphql:"workerPool"`
}

// LockBlock returns the lock status as a value suitable for d.Set("lock", ...).
func (s *Stack) LockBlock() []any {
	block := map[string]any{
		"locked":    s.LockedAt != nil,
		"locked_at": 0,
		"locked_by": "",
		"note":      "",
	}
	if s.LockedAt != nil {
		block["locked_at"] = *s.LockedAt
	}
	if s.LockedBy != nil {
		block["locked_by"] = *s.LockedBy
	}
	if s.LockNote != nil {
		block["note"] = *s.LockNote
	}
	return []any{block}
}

// LockSchema returns the schema definition for the lock block attribute.
func LockSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeList,
		Description: "Lock status of the stack.",
		Computed:    true,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"locked": {
					Type:        schema.TypeBool,
					Description: "Whether the stack is currently locked.",
					Computed:    true,
				},
				"locked_at": {
					Type:        schema.TypeInt,
					Description: "Unix timestamp when the stack was locked.",
					Computed:    true,
				},
				"locked_by": {
					Type:        schema.TypeString,
					Description: "Login of the user who locked the stack.",
					Computed:    true,
				},
				"note": {
					Type:        schema.TypeString,
					Description: "Note associated with the lock.",
					Computed:    true,
				},
			},
		},
	}
}

// ExportVCSSettings exports VCS settings into Terraform schema.
func (s *Stack) ExportVCSSettings(d *schema.ResourceData) error {
	if fieldName, vcsSettings := s.VCSSettings(); fieldName != "" {
		fieldValue := []any{vcsSettings}
		if vcsSettings == nil {
			fieldValue = nil
		}
		if err := d.Set(fieldName, fieldValue); err != nil {
			return errors.Wrapf(err, "error setting %s (resource)", fieldName)
		}
	}

	return nil
}

// IaC returns IaC settings of a stack.
func (s *Stack) IaCSettings() (string, map[string]any) {
	switch s.VendorConfig.Typename {
	case StackConfigVendorAnsible:
		return "ansible", singleKeyMap("playbook", s.VendorConfig.Ansible.Playbook)
	case StackConfigVendorCloudFormation:
		return "cloudformation", map[string]any{
			"entry_template_file": s.VendorConfig.CloudFormation.EntryTemplateName,
			"region":              s.VendorConfig.CloudFormation.Region,
			"stack_name":          s.VendorConfig.CloudFormation.StackName,
			"template_bucket":     s.VendorConfig.CloudFormation.TemplateBucket,
		}
	case StackConfigVendorKubernetes:
		return "kubernetes", map[string]any{
			"namespace":                s.VendorConfig.Kubernetes.Namespace,
			"kubectl_version":          s.VendorConfig.Kubernetes.KubectlVersion,
			"kubernetes_workflow_tool": s.VendorConfig.Kubernetes.KubernetesWorkflowTool,
		}
	case StackConfigVendorOpenTofu:
		return "opentofu", map[string]any{
			"enable_cpu_profiling": s.VendorConfig.OpenTofu.EnableCPUProfiling,
			"logging": []any{map[string]any{
				"concise": s.VendorConfig.OpenTofu.Concise,
			}},
			"external_state_access":  s.VendorConfig.OpenTofu.ExternalStateAccessEnabled,
			"lockfile_readonly":      s.VendorConfig.OpenTofu.LockfileReadonly,
			"use_smart_sanitization": s.VendorConfig.OpenTofu.UseSmartSanitization,
			"version":                s.VendorConfig.OpenTofu.Version,
			"workflow_tool":          s.VendorConfig.OpenTofu.WorkflowTool,
			"workspace":              s.VendorConfig.OpenTofu.Workspace,
		}
	case StackConfigVendorPulumi:
		return "pulumi", map[string]any{
			"login_url":  s.VendorConfig.Pulumi.LoginURL,
			"stack_name": s.VendorConfig.Pulumi.StackName,
		}
	case StackConfigVendorTerragrunt:
		return "terragrunt", map[string]any{
			"terraform_version":                      s.VendorConfig.Terragrunt.TerraformVersion,
			"terragrunt_version":                     s.VendorConfig.Terragrunt.TerragruntVersion,
			"use_run_all":                            s.VendorConfig.Terragrunt.UseRunAll,
			"use_smart_sanitization":                 s.VendorConfig.Terragrunt.UseSmartSanitization,
			"use_state_management":                   s.VendorConfig.Terragrunt.UseStateManagement,
			"skip_replan_when_run_all":               s.VendorConfig.Terragrunt.SkipReplanWhenRunAll,
			"skip_replan":                            s.VendorConfig.Terragrunt.SkipReplan,
			"prefix_resource_names_with_module_name": s.VendorConfig.Terragrunt.PrefixResourceNamesWithModuleName,
			"tool":                                   s.VendorConfig.Terragrunt.Tool,
		}
	}

	return "", nil
}

// VCSSettings returns VCS settings of a stack.
func (s *Stack) VCSSettings() (string, map[string]any) {
	switch s.Provider {
	case VCSProviderAzureDevOps:
		if s.VCSIntegration == nil {
			return "azure_devops", nil
		}
		return "azure_devops", map[string]any{
			"id":         s.VCSIntegration.ID,
			"project":    s.Namespace,
			"is_default": s.VCSIntegration.IsDefault,
		}
	case VCSProviderBitbucketCloud:
		if s.VCSIntegration == nil {
			return "bitbucket_cloud", nil
		}
		return "bitbucket_cloud", map[string]any{
			"id":         s.VCSIntegration.ID,
			"namespace":  s.Namespace,
			"is_default": s.VCSIntegration.IsDefault,
		}
	case VCSProviderBitbucketDatacenter:
		if s.VCSIntegration == nil {
			return "bitbucket_datacenter", nil
		}
		return "bitbucket_datacenter", map[string]any{
			"id":         s.VCSIntegration.ID,
			"namespace":  s.Namespace,
			"is_default": s.VCSIntegration.IsDefault,
		}
	case VCSProviderGitHubEnterprise:
		if s.VCSIntegration == nil {
			return "github_enterprise", nil
		}
		return "github_enterprise", map[string]any{
			"id":         s.VCSIntegration.ID,
			"namespace":  s.Namespace,
			"is_default": s.VCSIntegration.IsDefault,
		}
	case VCSProviderGitlab:
		if s.VCSIntegration == nil {
			return "gitlab", nil
		}
		return "gitlab", map[string]any{
			"id":         s.VCSIntegration.ID,
			"namespace":  s.Namespace,
			"is_default": s.VCSIntegration.IsDefault,
		}
	case VCSProviderRawGit:
		return "raw_git", map[string]any{
			"namespace": s.Namespace,
			"url":       s.RepositoryURL,
		}
	case VCSProviderOrigin:
		return "origin", map[string]any{}
	case VCSProviderShowcases:
		return "showcase", singleKeyMap("namespace", s.Namespace)
	case VCSProviderSpacelift:
		return "spacelift_repo", map[string]any{}
	}

	return "", nil
}

func PopulateStack(d *schema.ResourceData, stack *Stack) diag.Diagnostics {
	var diags diag.Diagnostics
	d.Set("administrative", stack.Administrative)
	d.Set("after_apply", stack.Hooks.AfterApply)
	d.Set("after_destroy", stack.Hooks.AfterDestroy)
	d.Set("after_init", stack.Hooks.AfterInit)
	d.Set("after_perform", stack.Hooks.AfterPerform)
	d.Set("after_plan", stack.Hooks.AfterPlan)
	d.Set("after_run", stack.Hooks.AfterRun)
	d.Set("autodeploy", stack.Autodeploy)
	d.Set("autoretry", stack.Autoretry)
	d.Set("aws_assume_role_policy_statement", stack.Integrations.AWS.AssumeRolePolicyStatement)
	d.Set("before_apply", stack.Hooks.BeforeApply)
	d.Set("before_destroy", stack.Hooks.BeforeDestroy)
	d.Set("before_init", stack.Hooks.BeforeInit)
	d.Set("before_perform", stack.Hooks.BeforePerform)
	d.Set("before_plan", stack.Hooks.BeforePlan)
	d.Set("branch", stack.Branch)
	d.Set("description", stack.Description)
	d.Set("enable_local_preview", stack.LocalPreviewEnabled)
	d.Set("enable_well_known_secret_masking", stack.EnableWellKnownSecretMasking)
	d.Set("enable_sensitive_outputs_upload", stack.EnableSensitiveOutputUpload)
	d.Set("github_action_deploy", stack.GitHubActionDeploy)
	d.Set("allow_run_promotion", stack.GitHubActionDeploy)
	d.Set("manage_state", stack.ManagesStateFile)
	d.Set("name", stack.Name)
	d.Set("project_root", stack.ProjectRoot)
	d.Set("protect_from_deletion", stack.ProtectFromDeletion)
	d.Set("repository", stack.Repository)
	d.Set("runner_image", stack.RunnerImage)
	d.Set("space_id", stack.Space)
	d.SetId(stack.ID)
	d.Set("slug", stack.ID)
	if err := internal.SetULID(d, stack.ULID); err != nil {
		return diag.FromErr(err)
	}
	d.Set("lock", stack.LockBlock())

	// prevent_changes_when_locked is provider-only (the API never returns it).
	// Stacks created before it existed have it as null in state, which SDKv2
	// collapses back to null during an apply-time re-plan (e.g. unknown
	// space_id), causing "inconsistent final plan". Re-set the current value,
	// which defaults to false, so state is never null.
	d.Set("prevent_changes_when_locked", d.Get("prevent_changes_when_locked"))

	if err := stack.ExportVCSSettings(d); err != nil {
		return diag.FromErr(err)
	}

	labels := schema.NewSet(schema.HashString, []any{})
	for _, label := range stack.Labels {
		labels.Add(label)
	}
	d.Set("labels", labels)

	globs := schema.NewSet(schema.HashString, []any{})
	for _, gb := range stack.AdditionalProjectGlobs {
		globs.Add(gb)
	}
	d.Set("additional_project_globs", globs)

	gitSparseCheckoutPaths := schema.NewSet(schema.HashString, []any{})
	for _, path := range stack.GitSparseCheckoutPaths {
		gitSparseCheckoutPaths.Add(path)
	}
	d.Set("git_sparse_checkout_paths", gitSparseCheckoutPaths)

	// Clear every vendor block except the block of the vendor that the
	// backend returns. After a failed stack mutation, SDKv2 can save the
	// planned vendor block, and the next plan then shows no diff.
	for typename, block := range stackVendorBlocks {
		if typename != stack.VendorConfig.Typename {
			d.Set(block, nil)
		}
	}

	switch stack.VendorConfig.Typename {
	case StackConfigVendorAnsible:
		m := map[string]any{
			"playbook": stack.VendorConfig.Ansible.Playbook,
		}

		d.Set("ansible", []any{m})
	case StackConfigVendorCloudFormation:
		m := map[string]any{
			"entry_template_file": stack.VendorConfig.CloudFormation.EntryTemplateName,
			"region":              stack.VendorConfig.CloudFormation.Region,
			"stack_name":          stack.VendorConfig.CloudFormation.StackName,
			"template_bucket":     stack.VendorConfig.CloudFormation.TemplateBucket,
		}

		d.Set("cloudformation", []any{m})
	case StackConfigVendorKubernetes:
		m := map[string]any{
			"namespace":                stack.VendorConfig.Kubernetes.Namespace,
			"kubectl_version":          stack.VendorConfig.Kubernetes.KubectlVersion,
			"kubernetes_workflow_tool": stack.VendorConfig.Kubernetes.KubernetesWorkflowTool,
		}

		d.Set("kubernetes", []any{m})
	case StackConfigVendorOpenTofu:
		// Check whether the user's .tf config uses the opentofu block.
		// During Read, GetRawConfig() may be null, so we also check whether
		// the opentofu block is already present in state (set by a prior Create/Update).
		rawConfig := d.GetRawConfig()
		userHasOpenTofuBlock := !rawConfig.IsNull() && !rawConfig.GetAttr("opentofu").IsNull()
		if !userHasOpenTofuBlock {
			if otState, ok := d.GetOk("opentofu"); ok {
				if otList, ok := otState.([]any); ok && len(otList) > 0 {
					userHasOpenTofuBlock = true
				}
			}
		}

		if userHasOpenTofuBlock {
			m := map[string]any{
				"enable_cpu_profiling": stack.VendorConfig.OpenTofu.EnableCPUProfiling,
				"logging": []any{map[string]any{
					"concise": stack.VendorConfig.OpenTofu.Concise,
				}},
				"external_state_access":  stack.VendorConfig.OpenTofu.ExternalStateAccessEnabled,
				"lockfile_readonly":      stack.VendorConfig.OpenTofu.LockfileReadonly,
				"use_smart_sanitization": stack.VendorConfig.OpenTofu.UseSmartSanitization,
				"version":                stack.VendorConfig.OpenTofu.Version,
				"workflow_tool":          stack.VendorConfig.OpenTofu.WorkflowTool,
				"workspace":              stack.VendorConfig.OpenTofu.Workspace,
			}
			d.Set("opentofu", []any{m})
		} else {
			diags = append(diags, diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  "Stack uses native OpenTofu vendor but config has no `opentofu` block",
				Detail:   "This stack has been migrated to the native OpenTofu vendor. Consider replacing `terraform_workflow_tool = \"OPEN_TOFU\"` with an `opentofu` block for full access to OpenTofu-specific features.",
			})
			// Backward compatibility: map native OpenTofu vendor config to terraform_*
			// fields so stacks migrated server-side from Terraform+OPEN_TOFU show no drift.
			d.Set("terraform_smart_sanitization", stack.VendorConfig.OpenTofu.UseSmartSanitization)
			if stack.VendorConfig.OpenTofu.Version != nil {
				d.Set("terraform_version", *stack.VendorConfig.OpenTofu.Version)
			} else {
				d.Set("terraform_version", nil)
			}
			d.Set("terraform_workflow_tool", "OPEN_TOFU")
			d.Set("terraform_workspace", stack.VendorConfig.OpenTofu.Workspace)
			d.Set("terraform_external_state_access", stack.VendorConfig.OpenTofu.ExternalStateAccessEnabled)
		}
	case StackConfigVendorPulumi:
		m := map[string]any{
			"login_url":  stack.VendorConfig.Pulumi.LoginURL,
			"stack_name": stack.VendorConfig.Pulumi.StackName,
		}

		d.Set("pulumi", []any{m})
	case StackConfigVendorTerragrunt:
		m := map[string]any{
			"terraform_version":                      stack.VendorConfig.Terragrunt.TerraformVersion,
			"terragrunt_version":                     stack.VendorConfig.Terragrunt.TerragruntVersion,
			"use_run_all":                            stack.VendorConfig.Terragrunt.UseRunAll,
			"use_smart_sanitization":                 stack.VendorConfig.Terragrunt.UseSmartSanitization,
			"use_state_management":                   stack.VendorConfig.Terragrunt.UseStateManagement,
			"skip_replan_when_run_all":               stack.VendorConfig.Terragrunt.SkipReplanWhenRunAll,
			"skip_replan":                            stack.VendorConfig.Terragrunt.SkipReplan,
			"prefix_resource_names_with_module_name": stack.VendorConfig.Terragrunt.PrefixResourceNamesWithModuleName,
			"tool":                                   stack.VendorConfig.Terragrunt.Tool,
		}

		d.Set("terragrunt", []any{m})

	default:
		d.Set("terraform_smart_sanitization", stack.VendorConfig.Terraform.UseSmartSanitization)
		if stack.VendorConfig.Terraform.Version != nil {
			d.Set("terraform_version", *stack.VendorConfig.Terraform.Version)
		} else {
			d.Set("terraform_version", nil)
		}
		d.Set("terraform_workflow_tool", stack.VendorConfig.Terraform.WorkflowTool)
		d.Set("terraform_workspace", stack.VendorConfig.Terraform.Workspace)
		d.Set("terraform_external_state_access", stack.VendorConfig.Terraform.ExternalStateAccessEnabled)
	}

	if workerPool := stack.WorkerPool; workerPool != nil {
		d.Set("worker_pool_id", workerPool.ID)
	} else {
		d.Set("worker_pool_id", nil)
	}

	return diags
}

func singleKeyMap(key, val string) map[string]any {
	return map[string]any{key: val}
}
