package bootstrap

import "github.com/AlleyBo55/gocode/internal/report"

// BootstrapGraph defines the bootstrap stage dependency graph.
type BootstrapGraph struct {
	Stages []string `json:"stages"`
}

// BuildBootstrapGraph returns the default bootstrap graph with all stages.
func BuildBootstrapGraph() *BootstrapGraph {
	return &BootstrapGraph{
		Stages: []string{
			"top-level prefetch side effects",
			"warning handler and environment guards",
			"CLI parser and pre-action trust gate",
			"setup() + commands/agents parallel load",
			"deferred init after trust",
			"mode routing: local / remote / ssh / teleport / direct-connect / deep-link",
			"query engine submit loop",
		},
	}
}

// Render returns a Markdown-formatted representation of the bootstrap graph.
func (bg *BootstrapGraph) Render() string {
	b := report.New().Title("Bootstrap Graph")
	for _, stage := range bg.Stages {
		b.Bulletf("%s", stage)
	}
	return b.String()
}
