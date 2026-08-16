package service

import (
	"testing"

	"github.com/ejinagrid/ejinagrid/internal/domain"
)

// TestWorkOrder_ClosureReleasesCabinAndAnomaly checks the end of the maintenance
// closed loop: closing a reviewed work order that was raised for a Level-1
// anomaly must resolve that anomaly, return the cabin to service, and let the
// next inspection be dispatched.
func TestWorkOrder_ClosureReleasesCabinAndAnomaly(t *testing.T) {
	d, _ := newTestDispatch(t)

	a, err := d.ReportAnomaly("c1", domain.Level1, "module overtemp", "ops")
	if err != nil {
		t.Fatalf("report anomaly: %v", err)
	}

	wo, err := d.OpenWorkOrder("c1", a.ID, "replace module", "cell module degraded", "tech-1", certifiedInspector())
	if err != nil {
		t.Fatalf("open work order: %v", err)
	}
	if _, err := d.StartWorkOrder(wo.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	if _, err := d.SubmitWorkOrderForReview(wo.ID); err != nil {
		t.Fatalf("submit for review: %v", err)
	}
	if _, err := d.ReviewWorkOrder(wo.ID, "insp-1", "verified repaired"); err != nil {
		t.Fatalf("review: %v", err)
	}

	closed, err := d.CloseWorkOrder(wo.ID)
	if err != nil {
		t.Fatalf("close: %v", err)
	}
	if closed.State != domain.WorkOrderClosed {
		t.Fatalf("work order state = %s, want closed", closed.State)
	}

	gotAnomaly, err := d.Anomaly(a.ID)
	if err != nil {
		t.Fatalf("read anomaly: %v", err)
	}
	if gotAnomaly.State != domain.AnomalyResolved {
		t.Errorf("anomaly state = %s, want resolved once the work order closed", gotAnomaly.State)
	}
	if gotAnomaly.ResolvedAt.IsZero() {
		t.Errorf("anomaly resolved_at must be recorded on closure")
	}

	cabin, err := d.Cabin("c1")
	if err != nil {
		t.Fatalf("read cabin: %v", err)
	}
	if cabin.Status != domain.CabinStatusOperational {
		t.Errorf("cabin status = %s, want operational once the work order closed", cabin.Status)
	}

	if _, err := d.DispatchInspection("c1", certifiedInspector()); err != nil {
		t.Errorf("dispatching the next inspection after closure: %v", err)
	}
}
