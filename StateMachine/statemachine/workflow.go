package statemachine

import "slices"

type Workflow struct {
	name         string
	description  string
	state        State
	components   []Component
	rules        map[*Component][]Rule
	stateManager func(c *Component) error
}

// NewWorkflow returns a Workflow with default config
func NewWorkflow(name, description string) *Workflow {
	return &Workflow{
		name:         name,
		description:  description,
		state:        PENDING,
		components:   make([]Component, 0),
		rules:        make(map[*Component][]Rule, 0),
		stateManager: func(c *Component) error { return nil },
	}
}

func (wf *Workflow) WithComponents(cl []Component) *Workflow {
	for _, c := range cl {
		if !slices.ContainsFunc(wf.components, func(existing Component) bool {
			return existing.name == c.name
		}) {
			wf.components = append(wf.components, c)
		}
	}
	return wf
}

func (wf *Workflow) registerRule(initiatingComponent *Component, r Rule) {
	componentRules := wf.rules[initiatingComponent]
	// check if the list contains the rule
	if !slices.Contains(componentRules, r) {
		wf.rules[initiatingComponent] = append(componentRules, r)
	}
}
