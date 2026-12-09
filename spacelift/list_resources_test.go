package spacelift

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type node = map[string]any

// TestListResources lists every type through the muxed provider against a fake
// API. Search queries are served in two pages.
func TestListResources(t *testing.T) {
	with := func(extra node, nodes ...node) []node {
		for _, n := range nodes {
			n["name"] = "Name " + n["id"].(string)
			for k, v := range extra {
				n[k] = v
			}
		}
		return nodes
	}
	// The empty ULID must be skipped.
	ulids := func(extra node) []node {
		return with(extra, node{"id": "old", "ulid": ""}, node{"id": "one", "ulid": "U1"}, node{"id": "two", "ulid": "U2"})
	}
	ids := func(extra node) []node { return with(extra, node{"id": "A"}, node{"id": "B"}) }
	// The API returns a space as its ID on some types and as an object on others.
	spaceID, space := node{"space": "root"}, node{"space": node{"id": "root"}}
	// Populating a stack or module needs the objects the API always returns.
	stack := node{"space": "root", "integrations": node{}, "vendorConfig": node{"__typename": "StackConfigVendorTerraform"}}
	module := node{"space": "root", "integrations": node{}}
	// Integrations provided by Spacelift, system roles and global plugin templates
	// belong to no account and must be skipped.
	aiIntegrations := append(
		ids(node{"space": node{"id": "root"}, "provider": aiProviderAnthropic}),
		node{"id": "provided", "name": "provided", "provider": aiProviderAnthropic, "isSpaceliftProvided": true, "space": nil},
	)
	roles := append(ids(nil), node{"id": "system", "name": "system", "isSystem": true})
	pluginTemplates := append(ulids(nil), node{"id": "global", "name": "global", "ulid": "U3", "isGlobal": true})
	// The search finds default integrations the session can't read.
	vcsIntegrations := func() []node { return append(ulids(space), node{"id": "default", "unreadable": true}) }
	// root and legacy must be skipped.
	spaces := []node{
		{"id": "root", "name": "root", "parentSpace": nil},
		{"id": "legacy", "name": "legacy", "parentSpace": "root"},
		{"id": "a", "name": "a", "parentSpace": "root"},
		{"id": "b", "name": "b", "parentSpace": "a"},
	}

	for _, tc := range []struct {
		typeName, field, identity string
		nodes                     []node
		want                      []string
	}{
		{"spacelift_stack", "searchStacks", "ulid", ulids(stack), []string{"U1", "U2"}},
		{"spacelift_module", "searchModules", "ulid", ulids(module), []string{"U1", "U2"}},
		{"spacelift_context", "searchContexts", "ulid", ulids(spaceID), []string{"U1", "U2"}},
		{"spacelift_policy", "searchPolicies", "ulid", ulids(spaceID), []string{"U1", "U2"}},
		{"spacelift_worker_pool", "searchWorkerPools", "id", ids(spaceID), []string{"A", "B"}},
		{"spacelift_aws_integration", "awsIntegrations", "id", ids(spaceID), []string{"A", "B"}},
		{"spacelift_azure_integration", "azureIntegrations", "id", ids(spaceID), []string{"A", "B"}},
		{"spacelift_space", "searchSpaces", "id", spaces, []string{"a", "b"}},
		{"spacelift_ai_integration", "aiIntegrations", "id", aiIntegrations, []string{"A", "B"}},
		{"spacelift_plugin", "plugins", "ulid", ulids(node{"spaceDetails": node{"id": "root"}}), []string{"U1", "U2"}},
		{"spacelift_repo", "searchRepos", "ulid", ulids(space), []string{"U1", "U2"}},
		{"spacelift_named_webhook", "searchNamedWebhooksIntegrations", "ulid", ulids(space), []string{"U1", "U2"}},
		{"spacelift_template", "searchTemplates", "ulid", ulids(space), []string{"U1", "U2"}},
		{"spacelift_blueprint", "searchBlueprints", "ulid", ulids(space), []string{"U1", "U2"}},
		{"spacelift_azure_devops_integration", "searchVCSIntegrations", "ulid", vcsIntegrations(), []string{"U1", "U2"}},
		{"spacelift_bitbucket_datacenter_integration", "searchVCSIntegrations", "ulid", vcsIntegrations(), []string{"U1", "U2"}},
		{"spacelift_gitlab_integration", "searchVCSIntegrations", "ulid", vcsIntegrations(), []string{"U1", "U2"}},
		{"spacelift_role", "roles", "id", roles, []string{"A", "B"}},
		{"spacelift_saved_filter", "savedFilters", "id", ids(nil), []string{"A", "B"}},
		{"spacelift_plugin_template", "pluginTemplates", "ulid", pluginTemplates, []string{"U1", "U2"}},
	} {
		t.Run(tc.typeName, func(t *testing.T) {
			url, _ := fakeListAPI(t, tc.field, tc.nodes)
			server, schemas := newListTestProvider(t, url)
			resourceType := schemas.ResourceSchemas[tc.typeName].ValueType()
			identityType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{tc.identity: tftypes.String}}

			var got []string
			for _, result := range listResults(t, server, schemas, tc.typeName, nil, 0, true) {
				identity := stringAttribute(t, result.Identity.IdentityData, identityType, tc.identity)
				if attr := stringAttribute(t, result.Resource, resourceType, tc.identity); attr != identity {
					t.Errorf("resource %s %q does not match identity %q", tc.identity, attr, identity)
				}
				if result.DisplayName == "" {
					t.Errorf("%s has no display name", identity)
				}
				got = append(got, identity)
			}
			assertStrings(t, got, tc.want...)

			limited := listResults(t, server, schemas, tc.typeName, nil, 1, false)
			if len(limited) != 1 || limited[0].Resource != nil {
				t.Errorf("limit 1 without resource: got %+v", limited)
			}
		})
	}
}

// TestListChildResources lists the types that are read through a parent. Each
// parent search returns three parents, the first with an empty ULID, which must
// be skipped.
func TestListChildResources(t *testing.T) {
	parents := func(prefix string, child node) []node {
		nodes := []node{{"id": prefix + "0", "ulid": ""}, {"id": prefix + "1", "ulid": "U" + prefix + "1"}, {"id": prefix + "2", "ulid": "U" + prefix + "2"}}
		for _, n := range nodes {
			n["name"] = "Name " + n["id"].(string)
			for k, v := range child {
				n[k] = v
			}
		}
		return nodes
	}
	stacks := func(child node) map[string][]node { return map[string][]node{"searchStacks": parents("S", child)} }
	projects := func(child node) map[string][]node {
		return map[string][]node{"searchStacks": parents("S", child), "searchModules": parents("M", child)}
	}
	// Attachments made by an autoattach label must be skipped.
	attachments := func(field, other string) map[string][]node {
		return projects(node{field: []node{{"id": "A1", other: "X"}, {"id": "auto", other: "Y", "isAutoattached": true}}})
	}
	// Each list must keep its own type of config element.
	config := node{"config": []node{
		{"id": "VAR", "type": "ENVIRONMENT_VARIABLE", "checksum": "c1", "value": "v"},
		{"id": "file.txt", "type": "FILE_MOUNT", "checksum": "c2"},
	}}
	configs := map[string][]node{"searchStacks": parents("S", config), "searchModules": parents("M", config), "searchContexts": parents("C", config)}
	schedule := []string{"* * * * *"}

	for _, tc := range []struct {
		typeName string
		identity []string
		fields   map[string][]node
		// The resource ID and the identity of each result.
		want []string
	}{
		{"spacelift_webhook", []string{"stack_ulid", "id"},
			projects(node{"integrations": node{"webhooks": []node{{"id": "W1", "endpoint": "https://example.com"}}}}),
			[]string{"W1 US1,W1", "W1 US2,W1", "W1 UM1,W1", "W1 UM2,W1"}},
		{"spacelift_drift_detection", []string{"stack_ulid"},
			map[string][]node{"searchStacks": append(
				parents("S", node{"integrations": node{"driftDetection": node{"schedule": schedule}}}),
				node{"id": "none", "ulid": "UNONE", "name": "none", "integrations": node{"driftDetection": node{"schedule": []string{}}}},
				node{"id": "null", "ulid": "UNULL", "name": "null", "integrations": nil},
			)},
			[]string{"S1 US1", "S2 US2"}},
		{"spacelift_scheduled_run", []string{"stack_ulid", "schedule_id"},
			stacks(node{"scheduledRuns": []node{{"id": "R1", "name": "nightly", "cronSchedule": schedule}}}),
			[]string{"S1/R1 US1,R1", "S2/R1 US2,R1"}},
		{"spacelift_scheduled_task", []string{"stack_ulid", "schedule_id"},
			stacks(node{"scheduledTasks": []node{{"id": "T1", "command": "ls", "cronSchedule": schedule}}}),
			[]string{"S1/T1 US1,T1", "S2/T1 US2,T1"}},
		{"spacelift_scheduled_delete_stack", []string{"stack_ulid", "schedule_id"},
			stacks(node{"scheduledDeletes": []node{{"id": "D1", "timestampSchedule": 5}}}),
			[]string{"S1/D1 US1,D1", "S2/D1 US2,D1"}},
		{"spacelift_context_attachment", []string{"stack_ulid", "attachment_id"}, attachments("attachedContexts", "contextId"),
			[]string{"X/A1 US1,A1", "X/A1 US2,A1", "X/A1 UM1,A1", "X/A1 UM2,A1"}},
		{"spacelift_policy_attachment", []string{"stack_ulid", "attachment_id"}, attachments("attachedPolicies", "policyId"),
			[]string{"X/A1 US1,A1", "X/A1 US2,A1", "X/A1 UM1,A1", "X/A1 UM2,A1"}},
		{"spacelift_aws_integration_attachment", []string{"stack_ulid", "attachment_id"}, attachments("attachedAwsIntegrations", "integrationId"),
			[]string{"X/S1 US1,A1", "X/S2 US2,A1", "X/M1 UM1,A1", "X/M2 UM2,A1"}},
		{"spacelift_azure_integration_attachment", []string{"stack_ulid", "attachment_id"}, attachments("attachedAzureIntegrations", "integrationId"),
			[]string{"X/S1 US1,A1", "X/S2 US2,A1", "X/M1 UM1,A1", "X/M2 UM2,A1"}},
		{"spacelift_stack_dependency", []string{"stack_ulid", "dependency_id"},
			stacks(node{"dependsOn": []node{{"id": "D1", "stack": node{"id": "S"}, "dependsOnStack": node{"id": "other"}}}}),
			[]string{"S/D1 US1,D1", "S/D1 US2,D1"}},
		{"spacelift_stack_dependency_reference", []string{"stack_ulid", "dependency_id", "reference_id"},
			stacks(node{"dependsOn": []node{{"id": "D1", "references": []node{{"id": "R1", "inputName": "in", "outputName": "out"}}}}}),
			[]string{"S1/D1/R1 US1,D1,R1", "S2/D1/R1 US2,D1,R1"}},
		{"spacelift_named_webhook_secret_header", []string{"webhook_ulid", "key"},
			map[string][]node{"searchNamedWebhooksIntegrations": parents("W", node{"secretHeaders": []string{"k1", "k2"}})},
			[]string{"W1/k1 UW1,k1", "W1/k2 UW1,k2", "W2/k1 UW2,k1", "W2/k2 UW2,k2"}},
		{"spacelift_environment_variable", []string{"parent_ulid", "name"}, configs,
			[]string{"stack/S1/VAR US1,VAR", "stack/S2/VAR US2,VAR", "module/M1/VAR UM1,VAR", "module/M2/VAR UM2,VAR", "context/C1/VAR UC1,VAR", "context/C2/VAR UC2,VAR"}},
		{"spacelift_mounted_file", []string{"parent_ulid", "relative_path"}, configs,
			[]string{"stack/S1/file.txt US1,file.txt", "stack/S2/file.txt US2,file.txt", "module/M1/file.txt UM1,file.txt", "module/M2/file.txt UM2,file.txt", "context/C1/file.txt UC1,file.txt", "context/C2/file.txt UC2,file.txt"}},
	} {
		t.Run(tc.typeName, func(t *testing.T) {
			url, _ := fakeListAPIs(t, tc.fields)
			server, schemas := newListTestProvider(t, url)
			resourceType := schemas.ResourceSchemas[tc.typeName].ValueType()
			identityType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}
			for _, attribute := range tc.identity {
				identityType.AttributeTypes[attribute] = tftypes.String
			}

			var got []string
			for _, result := range listResults(t, server, schemas, tc.typeName, nil, 0, true) {
				var identity []string
				for _, attribute := range tc.identity {
					value := stringAttribute(t, result.Identity.IdentityData, identityType, attribute)
					if attr := stringAttribute(t, result.Resource, resourceType, attribute); attr != value {
						t.Errorf("resource %s %q does not match identity %q", attribute, attr, value)
					}
					identity = append(identity, value)
				}
				if result.DisplayName == "" {
					t.Errorf("%v has no display name", identity)
				}
				got = append(got, stringAttribute(t, result.Resource, resourceType, "id")+" "+strings.Join(identity, ","))
			}
			assertStrings(t, got, tc.want...)
		})
	}
}

// TestListPredicates checks the filters reach the search API as predicates.
func TestListPredicates(t *testing.T) {
	str := func(v string) tftypes.Value { return tftypes.NewValue(tftypes.String, v) }
	config := func(key string, value tftypes.Value) map[string]tftypes.Value {
		return map[string]tftypes.Value{
			"name":   str("prod-*"),
			"labels": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{str("x"), str("y")}),
			key:      value,
		}
	}

	const (
		name   = `{"field":"name","constraint":{"booleanEquals":null,"enumEquals":null,"stringMatches":["prod-*"]}}`
		labels = `{"field":"label","constraint":{"booleanEquals":null,"enumEquals":null,"stringMatches":null,"stringEquals":["x"]}},` +
			`{"field":"label","constraint":{"booleanEquals":null,"enumEquals":null,"stringMatches":null,"stringEquals":["y"]}}`
	)
	space := func(path string, descendants bool) string {
		return fmt.Sprintf(`{"field":"space","constraint":{"booleanEquals":null,"enumEquals":null,"stringMatches":null,"hierarchyNode":{"nodes":[{"equals":%q,"includeDescendants":%v}]}}}`, path, descendants)
	}

	for _, tc := range []struct {
		typeName, field string
		config          map[string]tftypes.Value
		want            string
	}{
		{"spacelift_stack", "searchStacks", config("space_id", str("a")),
			"[" + name + "," + space("root/a", false) + "," + labels + "]"},
		{"spacelift_policy", "searchPolicies", config("type", str("PLAN")),
			"[" + name + "," + labels + `,{"field":"type","constraint":{"booleanEquals":null,"enumEquals":["PLAN"],"stringMatches":null}}]`},
		// Spaces always search the parent's whole subtree.
		{"spacelift_space", "searchSpaces", config("parent_space_id", str("a")),
			"[" + name + "," + space("root/a", true) + "," + labels + "]"},
		{"spacelift_repo", "searchRepos", config("space_id", str("a")),
			"[" + name + "," + space("root/a", false) + "," + strings.ReplaceAll(labels, `"label"`, `"labels"`) + "]"},
		{"spacelift_gitlab_integration", "searchVCSIntegrations", config("space_id", str("a")),
			"[" + name + "," + space("root/a", false) + "," + labels + `,{"field":"provider","constraint":{"booleanEquals":null,"enumEquals":["GITLAB"],"stringMatches":null}}]`},
	} {
		t.Run(tc.typeName, func(t *testing.T) {
			url, predicates := fakeListAPI(t, tc.field, nil)
			server, schemas := newListTestProvider(t, url)
			listResults(t, server, schemas, tc.typeName, tc.config, 0, false)

			if len(*predicates) != 1 || (*predicates)[0] != tc.want {
				t.Errorf("predicates:\n got %v\nwant %s", *predicates, tc.want)
			}
		})
	}
}

// TestListConfigErrors checks invalid configs fail before calling the API.
func TestListConfigErrors(t *testing.T) {
	for _, tc := range []struct {
		typeName string
		config   map[string]tftypes.Value
		want     string
	}{
		{"spacelift_policy", map[string]tftypes.Value{"type": tftypes.NewValue(tftypes.String, "PLANN")}, "invalid policy type"},
		{"spacelift_stack", map[string]tftypes.Value{"include_child_spaces": tftypes.NewValue(tftypes.Bool, true)}, "missing space_id"},
		{"spacelift_space", map[string]tftypes.Value{"include_child_spaces": tftypes.NewValue(tftypes.Bool, true)}, "missing parent_space_id"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("unexpected API call") }))
			t.Cleanup(server.Close)
			provider, schemas := newListTestProvider(t, server.URL)

			stream, err := provider.ListResource(t.Context(), &tfprotov6.ListResourceRequest{
				TypeName: tc.typeName,
				Config:   dynamicValue(t, schemas.ListResourceSchemas[tc.typeName].ValueType(), tc.config),
			})
			if err != nil {
				t.Fatal(err)
			}

			var summaries []string
			for result := range stream.Results {
				for _, d := range result.Diagnostics {
					summaries = append(summaries, d.Summary)
				}
			}
			assertStrings(t, summaries, tc.want)
		})
	}
}

// fakeListAPI serves nodes as the output of the query field, and the space
// tree root > a. The VCS integration search returns only IDs, and each node is
// read by ID with a query of its own. It returns its URL and the predicates of
// each search request.
func fakeListAPI(t *testing.T, field string, nodes []node) (string, *[]string) {
	return fakeListAPIs(t, map[string][]node{field: nodes})
}

// fakeListAPIs is fakeListAPI for several query fields.
func fakeListAPIs(t *testing.T, fields map[string][]node) (string, *[]string) {
	var predicates []string
	readByID := regexp.MustCompile(`(\w+)\(id: \$id\)`)
	search := regexp.MustCompile(`(search\w+)\(input: \$input\)`)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query     string `json:"query"`
			Variables struct {
				ID    string `json:"id"`
				Input struct {
					After      *string         `json:"after"`
					Predicates json.RawMessage `json:"predicates"`
				} `json:"input"`
			} `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("could not decode request: %v", err)
		}

		searched := search.FindStringSubmatch(body.Query)

		var output any
		switch {
		case r.Header.Get("Spacelift-GraphQL-Query") == "ListSpaceTree":
			output = node{"spaces": []node{{"id": "root", "parentSpace": nil}, {"id": "a", "parentSpace": "root"}}}
		case body.Variables.ID != "":
			var found node
			for _, nodes := range fields {
				for _, n := range nodes {
					if n["id"] == body.Variables.ID && n["unreadable"] == nil {
						found = n
					}
				}
			}
			output = node{readByID.FindStringSubmatch(body.Query)[1]: found}
		case searched == nil:
			output = fields
		default:
			field := searched[1]
			nodes := fields[field]
			predicates = append(predicates, string(body.Variables.Input.Predicates))
			// The last node is on the second page.
			page, hasNext := nodes[:max(len(nodes)-1, 0)], len(nodes) > 0
			if body.Variables.Input.After != nil {
				page, hasNext = nodes[len(nodes)-1:], false
			}
			edges := []node{}
			for _, n := range page {
				if field == "searchVCSIntegrations" {
					n = node{"id": n["id"]}
				}
				edges = append(edges, node{"node": n})
			}
			output = node{field: node{"edges": edges, "pageInfo": node{"hasNextPage": hasNext, "endCursor": "c1"}}}
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(node{"data": output}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)

	return server.URL, &predicates
}

func listResults(t *testing.T, server tfprotov6.ProviderServerWithListResource, schemas *tfprotov6.GetProviderSchemaResponse, typeName string, config map[string]tftypes.Value, limit int64, includeResource bool) []tfprotov6.ListResourceResult {
	t.Helper()

	stream, err := server.ListResource(t.Context(), &tfprotov6.ListResourceRequest{
		TypeName:        typeName,
		Config:          dynamicValue(t, schemas.ListResourceSchemas[typeName].ValueType(), config),
		Limit:           limit,
		IncludeResource: includeResource,
	})
	if err != nil {
		t.Fatal(err)
	}

	var results []tfprotov6.ListResourceResult
	for result := range stream.Results {
		for _, d := range result.Diagnostics {
			t.Fatalf("list: %s: %s", d.Summary, d.Detail)
		}
		results = append(results, result)
	}
	return results
}

// newListTestProvider returns the muxed provider, configured to talk to the
// fake API at url, and its schemas.
func newListTestProvider(t *testing.T, url string) (tfprotov6.ProviderServerWithListResource, *tfprotov6.GetProviderSchemaResponse) {
	t.Helper()

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"aud": url}).SignedString([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SPACELIFT_API_TOKEN", token)
	// A full API key takes precedence over the token, and CI sets one.
	for _, name := range []string{"SPACELIFT_API_KEY_ENDPOINT", "SPACELIFT_API_KEY_ID", "SPACELIFT_API_KEY_SECRET"} {
		t.Setenv(name, "")
	}

	muxed, err := testAccProtoV6MuxProviderFactories()["spacelift"]()
	if err != nil {
		t.Fatal(err)
	}
	server, ok := muxed.(tfprotov6.ProviderServerWithListResource)
	if !ok {
		t.Fatal("the muxed provider does not serve list resources")
	}

	schemas, err := server.GetProviderSchema(t.Context(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}

	configure, err := server.ConfigureProvider(t.Context(), &tfprotov6.ConfigureProviderRequest{
		Config: dynamicValue(t, schemas.Provider.ValueType(), nil),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range configure.Diagnostics {
		t.Fatalf("configure: %s: %s", d.Summary, d.Detail)
	}

	return server, schemas
}

// dynamicValue builds an object of typ, with the given attributes set and the
// rest null.
func dynamicValue(t *testing.T, typ tftypes.Type, set map[string]tftypes.Value) *tfprotov6.DynamicValue {
	t.Helper()
	attrs := map[string]tftypes.Value{}
	for name, attrType := range typ.(tftypes.Object).AttributeTypes {
		attrs[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range set {
		attrs[name] = value
	}
	value, err := tfprotov6.NewDynamicValue(typ, tftypes.NewValue(typ, attrs))
	if err != nil {
		t.Fatal(err)
	}
	return &value
}

func stringAttribute(t *testing.T, value *tfprotov6.DynamicValue, typ tftypes.Type, name string) string {
	t.Helper()

	object, err := value.Unmarshal(typ)
	if err != nil {
		t.Fatal(err)
	}
	var attrs map[string]tftypes.Value
	if err := object.As(&attrs); err != nil {
		t.Fatal(err)
	}
	var out string
	if err := attrs[name].As(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

func assertStrings(t *testing.T, got []string, want ...string) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
