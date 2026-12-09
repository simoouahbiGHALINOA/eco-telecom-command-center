package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/simoouahbiGHALINOA/eco-telecom-command-center/internal/commandcenter"
)

func main() {
	now := time.Now().UTC().Truncate(time.Second)
	center, err := commandcenter.NewCenter(
		[]commandcenter.Element{
			{ID: "site-nyc-01", Name: "Manhattan 5G cluster", Technology: "5G", Status: commandcenter.ElementOnline, CapacityMbps: 2400, UtilizationMbps: 1750},
			{ID: "core-east-1", Name: "Eastern fiber core", Technology: "Fiber", Status: commandcenter.ElementDegraded, CapacityMbps: 8000, UtilizationMbps: 4700},
			{ID: "site-bos-04", Name: "Boston LTE sector", Technology: "LTE", Status: commandcenter.ElementOffline, CapacityMbps: 900, UtilizationMbps: 120},
		},
		commandcenter.SLAPolicy{ResponseTarget: 15 * time.Minute, ResolutionTarget: 4 * time.Hour},
	)
	if err != nil {
		log.Fatal(err)
	}
	if err := center.RecordIncident(commandcenter.Incident{
		ID: "INC-204", ElementID: "core-east-1", Summary: "Elevated packet loss",
		Severity: commandcenter.SeverityMajor, OpenedAt: now.Add(-8 * time.Minute),
	}); err != nil {
		log.Fatal(err)
	}
	output, err := json.MarshalIndent(struct {
		Capacity commandcenter.CapacityReport `json:"capacity"`
		SLA      commandcenter.SLAReport      `json:"sla"`
	}{
		Capacity: center.Capacity(),
		SLA:      center.SLA(now),
	}, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(output))
}
