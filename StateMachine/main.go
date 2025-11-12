package main

import (
	"fmt"
	st "projectstate/statemachine"
)

func main() {
	setEmail := st.NewComponent("SetEmail", "User input their email").
				WithValidStates([]st.State{st.PENDING, st.PROCCESSING, st.FINISHED})

	sendVerification := st.NewComponent("SendVerificationEmail", "The system sends verification email to user").
						WithValidStates([]st.State{st.PENDING, st.PROCCESSING, st.FINISHED})

	

	wf := st.NewWorkflow("Signup", "").WithComponents([]st.Component{*setEmail, *sendVerification})

	fmt.Println("Signup workflow:", wf)
}
