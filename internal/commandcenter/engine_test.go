package commandcenter

import (
	"errors"
	"testing"
	"time"
)

func telecomCenter(t *testing.T) *Center {
	t.Helper()
	center, err := NewCenter(
		[]Element{
			{ID: "cell-1", Name: "Downtown 5G", Technology: "5G", Status: ElementOnline, CapacityMbps: 1000, UtilizationMbps: 700},
			{ID: "fiber-2", Name: "North backbone", Technology: "Fiber", Status: ElementDegraded, CapacityMbps: 500, UtilizationMbps: 350},
			{ID: "cell-3", Name: "Harbor LTE", Technology: "LTE", Status: ElementOffline, CapacityMbps: 200, UtilizationMbps: 50},
		},
		SLAPolicy{ResponseTarget: 15 * time.Minute, ResolutionTarget: 4 * time.Hour},
	)
	if err != nil {
		t.Fatal(err)
	}
	return center
}

func TestCapacityAppliesOperationalStatusToInventory(t *testing.T) {
	report := telecomCenter(t).Capacity()
	if report.NominalCapacityMbps != 1700 || report.OperationalCapacityMbps != 1300 ||
		report.UtilizationMbps != 1100 || report.AvailableMbps != 200 || report.UnservedMbps != 0 {
		t.Fatalf("unexpected capacity report: %#v", report)
	}
}

func TestCapacityReportsUnservedLoadAfterDegradation(t *testing.T) {
	center, err := NewCenter(
		[]Element{{ID: "cell-1", Name: "Downtown", Technology: "5G", Status: ElementDegraded, CapacityMbps: 100, UtilizationMbps: 80}},
		SLAPolicy{ResponseTarget: time.Minute, ResolutionTarget: time.Hour},
	)
	if err != nil {
		t.Fatal(err)
	}
	report := center.Capacity()
	if report.OperationalCapacityMbps != 60 || report.AvailableMbps != 0 || report.UnservedMbps != 20 {
		t.Fatalf("unexpected degraded capacity report: %#v", report)
	}
}

func TestIncidentSLATracksMetAndBreachedTargets(t *testing.T) {
	center := telecomCenter(t)
	opened := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	if err := center.RecordIncident(Incident{
		ID: "inc-1", ElementID: "cell-1", Summary: "Packet loss", Severity: SeverityMajor, OpenedAt: opened,
	}); err != nil {
		t.Fatal(err)
	}
	if err := center.RespondToIncident("inc-1", opened.Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := center.RespondToIncident("inc-1", opened.Add(5*time.Minute)); !errors.Is(err, ErrInvalidIncident) {
		t.Fatalf("repeated response error = %v, want invalid incident", err)
	}
	if err := center.ResolveIncident("inc-1", opened.Add(3*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := center.RecordIncident(Incident{
		ID: "inc-2", ElementID: "fiber-2", Summary: "Link instability", Severity: SeverityCritical, OpenedAt: opened,
	}); err != nil {
		t.Fatal(err)
	}
	report := center.SLA(opened.Add(5 * time.Hour))
	if report.ActiveIncidents != 1 || report.ResponseEvaluated != 1 || report.ResponseMet != 1 ||
		report.ResponseBreachedOpen != 1 || report.ResolutionEvaluated != 1 ||
		report.ResolutionMet != 1 || report.ResolutionBreachedOpen != 1 {
		t.Fatalf("unexpected SLA report: %#v", report)
	}
}

func TestIncidentRejectsUnknownInventoryAndInvalidTimeOrder(t *testing.T) {
	center := telecomCenter(t)
	opened := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	err := center.RecordIncident(Incident{
		ID: "inc-1", ElementID: "missing", Summary: "No element", Severity: SeverityMinor, OpenedAt: opened,
	})
	if !errors.Is(err, ErrUnknownElement) {
		t.Fatalf("RecordIncident() error = %v, want unknown element", err)
	}
	response := opened.Add(-time.Minute)
	err = center.RecordIncident(Incident{
		ID: "inc-2", ElementID: "cell-1", Summary: "Invalid response", Severity: SeverityMinor,
		OpenedAt: opened, RespondedAt: &response,
	})
	if !errors.Is(err, ErrInvalidIncident) {
		t.Fatalf("RecordIncident() error = %v, want invalid incident", err)
	}
}

func TestNewCenterValidatesSLAAndInventoryCapacity(t *testing.T) {
	_, err := NewCenter(nil, SLAPolicy{})
	if !errors.Is(err, ErrInvalidSLA) {
		t.Fatalf("NewCenter() error = %v, want invalid SLA", err)
	}
	_, err = NewCenter(
		[]Element{{ID: "bad", Name: "Bad load", Technology: "LTE", Status: ElementOnline, CapacityMbps: 10, UtilizationMbps: 11}},
		SLAPolicy{ResponseTarget: time.Minute, ResolutionTarget: time.Hour},
	)
	if !errors.Is(err, ErrInvalidElement) {
		t.Fatalf("NewCenter() error = %v, want invalid network element", err)
	}
}
