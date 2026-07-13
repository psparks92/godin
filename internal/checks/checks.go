// Package checks contains logic to check for availability and health of services/sites
package checks

import (
	"fmt"
	"net/http"

	"github.com/psparks92/godin/internal/config"
)

type CheckResult struct {
	Success        bool
	StatusCode     int
	FailureMessage string
}

func Check(target config.HealthTarget) (CheckResult, error) {
	response, err := http.Get(target.URL)
	if err != nil {
		fmt.Printf("Error pinging %s (%s): %v\n", target.Name, target.URL, err)
		return CheckResult{}, err
	}
	// fmt.Printf("response: %v\n", response.StatusCode)
	success := response.StatusCode/100 == 2 || response.StatusCode/100 == 3
	var message string
	if !success {
		message = response.Status
	}
	return CheckResult{
		StatusCode:     response.StatusCode,
		Success:        success,
		FailureMessage: message,
	}, nil
}
