package contract

import (
	"strings"
	"testing"
)

func TestRepliesMatchTheContractAndCannotPassForReceipts(t *testing.T) {
	for got, want := range map[string]string{
		BeginNotRunning:         "Recording is not running. Continue the workflow without publishing a plan.",
		BeginAlreadyRecorded(3): "This session is already recorded. Last accepted plan revision: 3. Publish the next plan with a higher revision.",
		BeginNotEligible:        "This session is not being recorded. Recording covers sessions started after it was turned on, within their first ten minutes. Continue the workflow without publishing a plan.",
		PlanNotRunning:          "Recording is not running. The plan was not saved. Continue the workflow.",
		PlanRevisionTooLow(0):   "The plan was not saved. Last accepted plan revision: 0. Send the complete plan again with a higher revision.",
		PlanNotRecorded:         "This session is not being recorded. The plan was not saved. Continue the workflow.",
		PlanTitlesNotAllowed:    "Plan titles are not saved for this recording. Continue the workflow.",
	} {
		if got != want {
			t.Errorf("reply = %q, want %q", got, want)
		}
		if strings.HasPrefix(got, BeginReceipt) || strings.HasPrefix(got, PlanReceipt) {
			t.Errorf("reply %q can pass for a receipt", got)
		}
	}
}
