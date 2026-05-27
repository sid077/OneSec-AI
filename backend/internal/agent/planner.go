// Package agent — planner.go decomposes a user instruction into ordered Steps.
package agent

import (
	"strings"

	"onesec-ai/backend/internal/models"
)

// Plan analyses the raw user input and returns an ordered list of Steps.
// The MVP uses keyword-matching rules to produce realistic step lists.
func Plan(input string) []models.Step {
	lower := strings.ToLower(input)

	var descriptions []string

	switch {
	case contains(lower, "return", "send back", "ship back"):
		descriptions = []string{
			"Open retailer website and log in to account",
			"Navigate to Order History and locate the item",
			"Initiate return request and select return reason",
			"Print or save the return shipping label",
			"Confirm drop-off location nearest to you",
			"Submit return and record confirmation number",
		}

	case contains(lower, "refund", "money back", "charge back"):
		descriptions = []string{
			"Log in to the retailer or payment platform",
			"Navigate to purchase history and locate the transaction",
			"Open refund / dispute request form",
			"Fill in reason and supporting details",
			"Submit refund request",
			"Record reference number and expected resolution date",
		}

	case contains(lower, "track", "where is", "delivery status", "shipping status"):
		descriptions = []string{
			"Retrieve the order or tracking number",
			"Visit the carrier tracking page",
			"Enter tracking number and check current status",
			"Record estimated delivery date",
			"Set up delivery notification if available",
		}

	case contains(lower, "cancel", "unsubscribe", "stop subscription"):
		descriptions = []string{
			"Log in to the service account",
			"Navigate to Account Settings or Subscription page",
			"Locate the cancel or unsubscribe option",
			"Confirm cancellation and note effective date",
			"Check for confirmation email",
		}

	case contains(lower, "support", "customer service", "complain", "complaint", "help me with"):
		descriptions = []string{
			"Find customer support contact page for the service",
			"Select the most appropriate support channel (chat/phone/email)",
			"Explain the issue clearly with order/account details",
			"Request escalation to a supervisor if first response is unsatisfactory",
			"Obtain a case or ticket reference number",
			"Confirm resolution steps and expected timeline",
		}

	case contains(lower, "book", "reserve", "appointment", "schedule"):
		descriptions = []string{
			"Navigate to the booking or reservation platform",
			"Search for available slots matching your criteria",
			"Select the preferred date, time, and option",
			"Fill in personal details and payment info",
			"Confirm booking and save confirmation code",
		}

	case contains(lower, "flight", "hotel", "travel", "trip"):
		descriptions = []string{
			"Search for available options across providers",
			"Filter by date, price, and preferences",
			"Compare top results and select best option",
			"Enter passenger or guest details",
			"Complete payment and capture confirmation",
			"Add to calendar and send itinerary",
		}

	case contains(lower, "price check", "compare price", "cheapest", "best deal"):
		descriptions = []string{
			"Identify the product or service to price-check",
			"Search across major retailers and marketplaces",
			"Record prices, shipping costs, and delivery windows",
			"Identify best overall value option",
			"Provide comparison summary",
		}

	default:
		descriptions = []string{
			"Analyse task requirements and identify target website",
			"Log in or authenticate as needed",
			"Navigate to the relevant section",
			"Perform the requested action",
			"Verify the action completed successfully",
			"Record outcome and any confirmation details",
		}
	}

	steps := make([]models.Step, len(descriptions))
	for i, desc := range descriptions {
		steps[i] = models.Step{
			ID:          newID(),
			Description: desc,
			Status:      models.StepPending,
			Order:       i + 1,
		}
	}
	return steps
}

// contains checks whether s includes any of the provided substrings.
func contains(s string, keywords ...string) bool {
	for _, kw := range keywords {
		if strings.Contains(s, kw) {
			return true
		}
	}
	return false
}
