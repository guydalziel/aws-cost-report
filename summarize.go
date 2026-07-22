package main

import (
	"sort"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/service/costexplorer/types"
)

// serviceCost is one row of a cost report: a service name and its total
// cost across every ResultByTime entry summarized.
type serviceCost struct {
	Service string
	Amount  float64
}

// summarize sums each service's cost across every entry in results (so a
// multi-period Cost Explorer response collapses into one combined report),
// and returns the rows sorted by service name plus the grand total.
func summarize(results []types.ResultByTime) ([]serviceCost, float64) {
	totals := map[string]float64{}
	for _, result := range results {
		for _, group := range result.Groups {
			service := group.Keys[0]
			for _, metric := range group.Metrics {
				amount, _ := strconv.ParseFloat(*metric.Amount, 64)
				totals[service] += amount
			}
		}
	}

	services := make([]string, 0, len(totals))
	for service := range totals {
		services = append(services, service)
	}
	sort.Strings(services)

	rows := make([]serviceCost, 0, len(services))
	var grandTotal float64
	for _, service := range services {
		amount := totals[service]
		rows = append(rows, serviceCost{Service: service, Amount: amount})
		grandTotal += amount
	}

	return rows, grandTotal
}
