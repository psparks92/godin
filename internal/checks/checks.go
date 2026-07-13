// Package checks contains logic to check for availability and health of services/sites
package checks

import (
	"fmt"
	"net/http"
	"time"

	"github.com/psparks92/godin/internal/config"
)

type CheckResult struct {
	Success        bool
	StatusCode     int
	FailureMessage string
	Latency        time.Duration
}

func Check(target config.HealthTarget) (CheckResult, error) {
	timeout, err := time.ParseDuration(fmt.Sprintf("%vs", target.Timeout))
	if target.Timeout == 0 {
		timeout = 60 * time.Second
	}
	if err != nil {
		return CheckResult{}, err
	}
	tr := &http.Transport{
		MaxIdleConns:       10,
		IdleConnTimeout:    timeout,
		DisableCompression: true,
	}
	client := &http.Client{Transport: tr}
	before := time.Now()
	response, err := client.Get(target.URL)
	elapsed := time.Since(before)
	if err != nil {
		return CheckResult{}, err
	}
	defer response.Body.Close()
	success := response.StatusCode/100 == 2 || response.StatusCode/100 == 3
	var message string
	if !success {
		message = response.Status
	}
	return CheckResult{
		StatusCode:     response.StatusCode,
		Success:        success,
		FailureMessage: message,
		Latency:        elapsed,
	}, nil
}
