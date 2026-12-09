package commandcenter

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvalidElement  = errors.New("invalid network element")
	ErrUnknownElement  = errors.New("unknown network element")
	ErrInvalidIncident = errors.New("invalid incident")
	ErrUnknownIncident = errors.New("unknown incident")
	ErrInvalidSLA      = errors.New("invalid SLA policy")
)

type ElementStatus string

const (
	ElementOnline   ElementStatus = "online"
	ElementDegraded ElementStatus = "degraded"
	ElementOffline  ElementStatus = "offline"
)

type Severity string

const (
	SeverityMinor    Severity = "minor"
	SeverityMajor    Severity = "major"
	SeverityCritical Severity = "critical"
)

type Element struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	Technology      string        `json:"technology"`
	Status          ElementStatus `json:"status"`
	CapacityMbps    int           `json:"capacity_mbps"`
	UtilizationMbps int           `json:"utilization_mbps"`
}

type Incident struct {
	ID          string     `json:"id"`
	ElementID   string     `json:"element_id"`
	Summary     string     `json:"summary"`
	Severity    Severity   `json:"severity"`
	OpenedAt    time.Time  `json:"opened_at"`
	RespondedAt *time.Time `json:"responded_at,omitempty"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty"`
}

type SLAPolicy struct {
	ResponseTarget   time.Duration `json:"response_target"`
	ResolutionTarget time.Duration `json:"resolution_target"`
}

type CapacityReport struct {
	NominalCapacityMbps     int `json:"nominal_capacity_mbps"`
	OperationalCapacityMbps int `json:"operational_capacity_mbps"`
	UtilizationMbps         int `json:"utilization_mbps"`
	AvailableMbps           int `json:"available_mbps"`
	UnservedMbps            int `json:"unserved_mbps"`
}

type SLAReport struct {
	ActiveIncidents        int `json:"active_incidents"`
	ResponseEvaluated      int `json:"response_evaluated"`
	ResponseMet            int `json:"response_met"`
	ResponseBreachedOpen   int `json:"response_breached_open"`
	ResolutionEvaluated    int `json:"resolution_evaluated"`
	ResolutionMet          int `json:"resolution_met"`
	ResolutionBreachedOpen int `json:"resolution_breached_open"`
}

type Center struct {
	elements  map[string]Element
	incidents map[string]Incident
	policy    SLAPolicy
}

func NewCenter(elements []Element, policy SLAPolicy) (*Center, error) {
	if policy.ResponseTarget <= 0 || policy.ResolutionTarget <= 0 {
		return nil, ErrInvalidSLA
	}
	center := &Center{
		elements:  make(map[string]Element, len(elements)),
		incidents: make(map[string]Incident),
		policy:    policy,
	}
	for _, element := range elements {
		if element.ID == "" || element.Name == "" || element.Technology == "" ||
			element.CapacityMbps < 1 || element.UtilizationMbps < 0 ||
			element.UtilizationMbps > element.CapacityMbps ||
			(element.Status != ElementOnline && element.Status != ElementDegraded && element.Status != ElementOffline) {
			return nil, fmt.Errorf("%w: %q", ErrInvalidElement, element.ID)
		}
		if _, exists := center.elements[element.ID]; exists {
			return nil, fmt.Errorf("%w: duplicate id %q", ErrInvalidElement, element.ID)
		}
		center.elements[element.ID] = element
	}
	return center, nil
}

func (c *Center) RecordIncident(incident Incident) error {
	if incident.ID == "" || incident.ElementID == "" || incident.Summary == "" || incident.OpenedAt.IsZero() ||
		(incident.Severity != SeverityMinor && incident.Severity != SeverityMajor && incident.Severity != SeverityCritical) {
		return ErrInvalidIncident
	}
	if _, exists := c.elements[incident.ElementID]; !exists {
		return ErrUnknownElement
	}
	if _, exists := c.incidents[incident.ID]; exists {
		return fmt.Errorf("%w: duplicate id %q", ErrInvalidIncident, incident.ID)
	}
	if incident.RespondedAt != nil && incident.RespondedAt.Before(incident.OpenedAt) {
		return ErrInvalidIncident
	}
	if incident.ResolvedAt != nil &&
		(incident.ResolvedAt.Before(incident.OpenedAt) || (incident.RespondedAt != nil && incident.ResolvedAt.Before(*incident.RespondedAt))) {
		return ErrInvalidIncident
	}
	if incident.RespondedAt != nil {
		incident.RespondedAt = timePointer(*incident.RespondedAt)
	}
	if incident.ResolvedAt != nil {
		incident.ResolvedAt = timePointer(*incident.ResolvedAt)
	}
	c.incidents[incident.ID] = incident
	return nil
}

func (c *Center) RespondToIncident(incidentID string, at time.Time) error {
	incident, exists := c.incidents[incidentID]
	if !exists {
		return ErrUnknownIncident
	}
	if incident.ResolvedAt != nil || incident.RespondedAt != nil || at.Before(incident.OpenedAt) {
		return ErrInvalidIncident
	}
	incident.RespondedAt = timePointer(at)
	c.incidents[incidentID] = incident
	return nil
}

func (c *Center) ResolveIncident(incidentID string, at time.Time) error {
	incident, exists := c.incidents[incidentID]
	if !exists {
		return ErrUnknownIncident
	}
	if incident.ResolvedAt != nil || at.Before(incident.OpenedAt) ||
		(incident.RespondedAt != nil && at.Before(*incident.RespondedAt)) {
		return ErrInvalidIncident
	}
	incident.ResolvedAt = timePointer(at)
	c.incidents[incidentID] = incident
	return nil
}

func (c *Center) Capacity() CapacityReport {
	var report CapacityReport
	for _, element := range c.elements {
		report.NominalCapacityMbps += element.CapacityMbps
		report.UtilizationMbps += element.UtilizationMbps
		operational := element.CapacityMbps
		switch element.Status {
		case ElementDegraded:
			operational = element.CapacityMbps * 60 / 100
		case ElementOffline:
			operational = 0
		}
		report.OperationalCapacityMbps += operational
	}
	report.AvailableMbps = report.OperationalCapacityMbps - report.UtilizationMbps
	if report.AvailableMbps < 0 {
		report.UnservedMbps = -report.AvailableMbps
		report.AvailableMbps = 0
	}
	return report
}

func (c *Center) SLA(now time.Time) SLAReport {
	var report SLAReport
	for _, incident := range c.incidents {
		responseDeadline := incident.OpenedAt.Add(c.policy.ResponseTarget)
		if incident.RespondedAt != nil {
			report.ResponseEvaluated++
			if !incident.RespondedAt.After(responseDeadline) {
				report.ResponseMet++
			}
		} else if now.After(responseDeadline) {
			report.ResponseBreachedOpen++
		}

		resolutionDeadline := incident.OpenedAt.Add(c.policy.ResolutionTarget)
		if incident.ResolvedAt != nil {
			report.ResolutionEvaluated++
			if !incident.ResolvedAt.After(resolutionDeadline) {
				report.ResolutionMet++
			}
		} else {
			report.ActiveIncidents++
			if now.After(resolutionDeadline) {
				report.ResolutionBreachedOpen++
			}
		}
	}
	return report
}

func timePointer(at time.Time) *time.Time {
	copy := at
	return &copy
}
