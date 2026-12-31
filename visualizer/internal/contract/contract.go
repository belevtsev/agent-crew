// Package contract owns the texts and markers shared by the plugin's MCP
// server, its hooks and its packaged workflow instructions.
package contract

import "fmt"

const (
	// A receipt is its marker, a colon and 43 base64url characters.
	BeginReceipt = "agent-crew:enrollment-accepted:v1"
	PlanReceipt  = "agent-crew:plan-accepted:v1"

	// A Codex fallback task is named CodexTaskPrefix, the canonical role,
	// CodexTaskSeparator and a short label.
	CodexTaskPrefix    = "agent_crew_"
	CodexTaskSeparator = "__"
)

// Replies to begin and plan calls that recorded nothing. None starts with a
// receipt marker, so a hook cannot take one for a receipt.
const (
	BeginNotRunning      = "Recording is not running. Continue the workflow without publishing a plan."
	BeginNotEligible     = "This session is not being recorded. Recording covers sessions started after it was turned on, within their first ten minutes. Continue the workflow without publishing a plan."
	PlanNotRunning       = "Recording is not running. The plan was not saved. Continue the workflow."
	PlanNotRecorded      = "This session is not being recorded. The plan was not saved. Continue the workflow."
	PlanTitlesNotAllowed = "Plan titles are not saved for this recording. Continue the workflow."
)

// BeginAlreadyRecorded answers a repeated begin call. The last revision is
// zero when no plan has been accepted.
func BeginAlreadyRecorded(last uint64) string {
	return fmt.Sprintf("This session is already recorded. Last accepted plan revision: %d. Publish the next plan with a higher revision.", last)
}

// PlanRevisionTooLow answers a plan whose revision does not follow the last one.
func PlanRevisionTooLow(last uint64) string {
	return fmt.Sprintf("The plan was not saved. Last accepted plan revision: %d. Send the complete plan again with a higher revision.", last)
}
