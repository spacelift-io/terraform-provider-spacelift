package structs

// PolicyAttachment is a single policy attachment embedded in a Policy.
type PolicyAttachment struct {
	ID       string `graphql:"id"`
	StackID  string `graphql:"stackId"`
	IsModule bool   `graphql:"isModule"`
}

// StackPolicyAttachment is the same attachment, embedded in its Stack or
// Module.
type StackPolicyAttachment struct {
	ID             string `graphql:"id"`
	PolicyID       string `graphql:"policyId"`
	IsAutoattached bool   `graphql:"isAutoattached"`
}
