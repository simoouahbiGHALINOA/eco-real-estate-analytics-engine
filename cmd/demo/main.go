package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-real-estate-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "inspection", Priority: 5},
		{ID: "secondary", Action: "inspection", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Real-estate operations: %v\n", result.Accepted)
}
