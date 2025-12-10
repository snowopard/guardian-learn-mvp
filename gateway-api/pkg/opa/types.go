package opa

// EvaluationResult represents the result of a policy evaluation
type EvaluationResult struct {
	Result struct {
		Allowed bool   `json:"allow"`
		Reason  string `json:"reason,omitempty"`
	} `json:"result"`
}

// Policy represents a Rego policy
type Policy struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	RegoCode    string `json:"rego_code"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

// PolicyBundle represents a bundle of policies
type PolicyBundle struct {
	ID       string            `json:"id"`
	Policies map[string]Policy `json:"policies"`
	Metadata map[string]string `json:"metadata"`
}
