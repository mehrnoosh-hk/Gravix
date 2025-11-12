package statemachine

type State string

const (
	PENDING     State = "pending"
	PROCCESSING State = "proccessing"
	FINISHED    State = "finished"
)

type Component struct {
	name        string
	description string
	state       State
	validStates []State
}

func NewComponent(name, description string) *Component {
	return &Component{
		name:        name,
		description: description,
		state:       PENDING,
		validStates: []State{PENDING},
	}
}

func (c *Component) WithValidStates(vs []State) *Component {
	c.validStates = vs
	return c
}

type Rule struct {
	dependantComponent *Component
	dependantState     State
}

func (c *Component) setState(s State) {
	c.state = s
}
