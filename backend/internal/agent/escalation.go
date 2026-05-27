// Package agent — escalation.go generates human-readable escalation questions.
package agent

import (
	"fmt"
	"strings"
)

// EscalationScenario holds the reason and question for a specific escalation.
type EscalationScenario struct {
	Reason   string
	Question string
}

// GenerateEscalation produces a contextual escalation based on the task input
// and the step that triggered it.
func GenerateEscalation(taskInput, stepDescription string) EscalationScenario {
	lower := strings.ToLower(taskInput)

	switch {
	case contains(lower, "return", "send back"):
		return EscalationScenario{
			Reason:   "Return reason selection required",
			Question: fmt.Sprintf("The retailer is asking for a return reason. Should I select 'Item not as described' or 'Changed my mind'? Task: %s", taskInput),
		}
	case contains(lower, "refund"):
		return EscalationScenario{
			Reason:   "Partial refund offer received",
			Question: fmt.Sprintf("The merchant is offering a partial refund of ~75%% of the original amount. Should I accept this partial refund or push for a full refund? Task: %s", taskInput),
		}
	case contains(lower, "support", "customer service"):
		return EscalationScenario{
			Reason:   "Identity verification required",
			Question: fmt.Sprintf("Customer support is asking to verify your identity with a code sent to your phone. Please confirm when you have received the code so I can proceed. Task: %s", taskInput),
		}
	case contains(lower, "cancel", "unsubscribe"):
		return EscalationScenario{
			Reason:   "Retention offer presented",
			Question: fmt.Sprintf("The service is offering a 3-month discount to stay. Should I accept the discount or proceed with cancellation? Task: %s", taskInput),
		}
	case contains(lower, "book", "reserve", "schedule"):
		return EscalationScenario{
			Reason:   "Multiple options available",
			Question: fmt.Sprintf("I found two suitable slots: Option A (morning, $45) and Option B (afternoon, $30). Which do you prefer? Task: %s", taskInput),
		}
	case contains(lower, "flight", "hotel", "travel"):
		return EscalationScenario{
			Reason:   "Payment confirmation required",
			Question: fmt.Sprintf("I'm ready to complete the booking for $%d. Please confirm you want me to proceed with payment. Task: %s", 299, taskInput),
		}
	default:
		return EscalationScenario{
			Reason:   "Human decision required",
			Question: fmt.Sprintf("I've reached a decision point while working on: '%s'. The current step '%s' requires your input. Should I proceed with the default option or wait for your specific instructions?", taskInput, stepDescription),
		}
	}
}
