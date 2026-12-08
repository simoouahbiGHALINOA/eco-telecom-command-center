package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-telecom-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "service-event", Priority: 5},
		{ID: "secondary", Action: "service-event", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Telecommunications operations: %v\n", result.Accepted)
}
