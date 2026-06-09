package model

type JDParseResult struct {
	Title             string   `json:"title"`
	Responsibilities  []string `json:"responsibilities"`
	RequiredSkills    []string `json:"requiredSkills"`
	PreferredSkills   []string `json:"preferredSkills"`
	Keywords          []string `json:"keywords"`
	Seniority         string   `json:"seniority"`
	Domain            string   `json:"domain"`
	EvaluationSignals []string `json:"evaluationSignals"`
}
