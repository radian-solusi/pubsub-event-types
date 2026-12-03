package v1

import "time"

const (
	// Sent by ebus-pipeline on waiting_for_offering -> offering and on the new
	// pra_effective -> offering (IsBookBuilding == false); ebus-order consumes it
	// to drop book-building orders whose yield exceeds the offering yield.
	EbusEmisiActionOfferingStarted = "offering_started"
	// Sent by ebus-pipeline on offering -> allotment; ebus-order consumes it to run
	// the allotment cleansing (unconfirmed BB, unapproved, invalid SID/SRE).
	EbusEmisiActionAllotmentStarted = "allotment_started"
	// Sent by ebus-pipeline when UpdatePipeline cancels >= 1 series while the emisi
	// is in book_building/waiting_for_offering/offering; ebus-order drops the active
	// orders of the cancelled series. The cancelled series are derived by ebus-order
	// from series.status, so the event carries no series list.
	EbusEmisiActionSeriesCancelled = "series_cancelled"
	// Sent by ebus-pipeline when the emisi moves to cancelled; ebus-order drops the
	// active orders of every series of that emisi.
	EbusEmisiActionPipelineCancelled = "pipeline_cancelled"
	// Sent by ebus-pipeline when the emisi moves to closed in the allotment stage;
	// starts the allotment chain (emisi stays processing). ebus-order rejects the
	// allotment orders that are not approved yet, then the emisi waits for the
	// KPEI fund-status file.
	EbusEmisiActionAllotmentClosed = "allotment_closed"
	// Sent by ebus-sync once the KPEI fund-status file is imported into the ledger;
	// ebus-order writes eligible_nominal and drops the orders whose status is N.
	EbusEmisiActionFundStatusImported = "fund_status_imported"
	// Sent by ebus-order when the eligible orders are final; ebus-allotment runs
	// the allotment engine and stores the result for manual review. ebus-allotment
	// ends this step with a Handoff to allotment_review, without an event.
	EbusEmisiActionAllotmentRequested = "allotment_requested"
	// Written by ebus-allotment into process_state_detail after the allotment run
	// is stored as a draft; no subscriber. The emisi stays processing until an
	// officer approves (-> allotment_finalized), rejects or reruns the run.
	EbusEmisiActionAllotmentReview = "allotment_review"
	// Sent by ebus-allotment after an officer approves the result; ebus-order
	// writes allotment_nominal and allotment_status_id, and ebus-sync uploads
	// FinalAllotmentIPOEBUS then waits for the KPEI final-status file.
	EbusEmisiActionAllotmentFinalized = "allotment_finalized"
	// Sent by ebus-sync once the KPEI final-status file is imported; ebus-order
	// drops the orders whose status is N and the last step moves process_state
	// back to published.
	EbusEmisiActionFinalStatusImported = "final_status_imported"
	// Written by ebus-sync into process_state_detail after OrderIPOEBUS and its
	// check file are uploaded; no subscriber. The emisi stays processing until the
	// KPEI fund-status file is imported (stage 2 polls this action).
	EbusEmisiActionOrderUploaded = "order_uploaded"
	// Written by ebus-sync into process_state_detail after FinalAllotmentIPOEBUS and
	// its check file are uploaded; no subscriber. The emisi stays processing until
	// the KPEI final-status file is imported (kpei-final-status-import polls this action).
	EbusEmisiActionFinalAllotmentUploaded = "final_allotment_uploaded"
)

// EbusEmisiProcessEvent: topic ebus-emisi-process-events. Sent by whichever service
// holds the active step; every subscriber must ignore the actions it does not own
// before claiming (no claim, no failure write, emisi stays processing).
type EbusEmisiProcessEvent struct {
	ProcessID string    `json:"process_id"` // UUIDv7; sama dengan EbusEmisiProcessDetail.ProcessID
	EmisiID   uint64    `json:"emisi_id"`
	Action    string    `json:"action"`
	CreatedAt time.Time `json:"created_at"`
}

// EbusEmisiProcessDetail is the JSON stored in emisi.process_state_detail.
type EbusEmisiProcessDetail struct {
	ProcessID   string         `json:"process_id"`
	Action      string         `json:"action"`
	RequestedAt time.Time      `json:"requested_at"`
	ClaimedAt   *time.Time     `json:"claimed_at,omitempty"`
	FinishedAt  *time.Time     `json:"finished_at,omitempty"`
	Result      map[string]int `json:"result,omitempty"` // offering: dropped, pending_confirm; allotment: dropped
	Error       string         `json:"error,omitempty"`
}
