package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-real-estate-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Calculate(analyticsengine.DefaultPortfolio())
	if err != nil {
		log.Fatal(err)
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(encoded))
}
