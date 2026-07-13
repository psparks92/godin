package main

import (
	"flag"
	"fmt"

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
	for _, target := range cfg.Targets {
		// fmt.Printf("Testing %v at %v with timeout %v\n", target.Name, target.URL, target.Timeout)
		result, err := checks.Check(target)
		if err != nil {
			fmt.Printf("Error checking %v: %v\n", target.Name, err)
		} else {
			if result.Success {
				fmt.Printf("%v is up: status code %v\n", target.Name, result.StatusCode)
			} else {
				fmt.Printf("Checked %v: Result %v status code, Failure message: %v\n", target.Name, result.StatusCode, result.FailureMessage)
			}
		}

	}
	//target := healthTarget{}
}
