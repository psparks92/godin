package main

import (
	"flag"
	"fmt"
	"strconv"
	"time"

	"github.com/psparks92/godin/internal/checks"
	"github.com/psparks92/godin/internal/config"
	// "os"
	// "gopkg.in/yaml.v3"
)

func main() {
	fConfig := flag.String("c", "config.yml", "Config file path")
	flag.Parse()
	cfg, err := config.ParseConfig(*fConfig)
	if err != nil {
		fmt.Printf("error: %s\n", err)
	} else {
		fmt.Printf("config parsed: %v targets\n", len(cfg.Targets))
	}
	fmt.Printf("%-19s %-8s %-6s %-9s %s\n", "NAME", "STATUS", "CODE", "LATENCY", "URL")
	for _, target := range cfg.Targets {
		result, err := checks.Check(target)
		if err != nil {
			fmt.Printf("Error checking %v: %v\n", target.Name, err)
		} else {
			status := "OK"
			if !result.Success {
				status = "FAIL"
			}
			code := strconv.Itoa(result.StatusCode)
			if result.StatusCode == -1 {
				code = "-"
			}
			fmt.Printf("%-19s %-8v %-6v %-9s %s\n", target.Name, status, code, result.Latency.Round(time.Millisecond), target.URL)
		}
	}
}
