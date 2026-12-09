package structs

// ContextAttachment is a single context attachment embedded in a Context.
type ContextAttachment struct {
	ID       string `graphql:"id"`
	StackID  string `graphql:"stackId"`
	IsModule bool   `graphql:"isModule"`
	Priority int    `graphql:"priority"`
}

// StackContextAttachment is the same attachment, embedded in its Stack or
// Module.
type StackContextAttachment struct {
	ID             string `graphql:"id"`
	ContextID      string `graphql:"contextId"`
	Priority       int    `graphql:"priority"`
	IsAutoattached bool   `graphql:"isAutoattached"`
}
