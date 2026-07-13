package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/psparks92/godin/internal/checks"
	"github.com/psparks92/godin/internal/config"
	// "os"
	// "gopkg.in/yaml.v3"
)

func main() {
	fConfig := flag.String("c", "config.yml", "Config file path")
	flag.Parse()
	// fmt.Printf("Loading file %v\n", *fConfig)
	cfg, err := config.ParseConfig(*fConfig)
	if err != nil {
		fmt.Printf("error: %s\n", err)
	} else {
		fmt.Printf("config parsed: %v targets\n", len(cfg.Targets))
	}
	fmt.Printf("NAME                STATUS   CODE   LATENCY   URL\n")
	for _, target := range cfg.Targets {
		result, err := checks.Check(target)
		if err != nil {
			fmt.Printf("Error checking %v: %v\n", target.Name, err)
		} else {
			if result.Success {
				fmt.Printf("%-19s %-8v %-6v %-9s %s\n", target.Name, result.StatusCode, result.StatusCode, result.Latency.Round(time.Millisecond), target.URL)
			} else {
				fmt.Printf("Checked %v: Result %v status code, Failure message: %v\n", target.Name, result.StatusCode, result.FailureMessage)
			}
		}
	}
	//target := healthTarget{}
}
