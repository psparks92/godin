// Package checks contains logic to check for availability and health of services/sites
package checks

import (
	"net/http"
	"time"

	"github.com/psparks92/godin/internal/config"
)

type CheckResult struct {
	Success        bool
	StatusCode     int
	FailureMessage string
	Latency        time.Duration
	Error          error
}

func Check(target config.HealthTarget) (CheckResult, error) {
	timeout := time.Duration(target.Timeout) * time.Second
	if target.Timeout == 0 {
		timeout = 60 * time.Second
	}
	before := time.Now()
	client := &http.Client{
		Timeout: timeout,
	}
	request, err := http.NewRequest(http.MethodGet, target.URL, nil)
	if err != nil {
		return CheckResult{}, err
	}
	if target.APIKey != "" {
		request.Header.Add("Authorization", "Bearer "+target.APIKey)
	}
	response, err := client.Do(request)
	elapsed := time.Since(before)
	if err != nil {
		return CheckResult{
			StatusCode:     -1,
			Success:        false,
			FailureMessage: err.Error(),
			Latency:        elapsed,
			Error:          err,
		}, nil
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
