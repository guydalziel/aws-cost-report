package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer/types"
	"github.com/droundy/goopt"
)

var selectedProfile = goopt.String([]string{"-p", "--profile"}, "", "Set the AWS profile to use")
var selectedMonth = goopt.String([]string{"-m", "--month"}, "", "Report on a specific month (YYYY-MM)")
var selectedStart = goopt.String([]string{"--start"}, "", "Start date for a custom range (YYYY-MM-DD, inclusive)")
var selectedEnd = goopt.String([]string{"--end"}, "", "End date for a custom range (YYYY-MM-DD, inclusive)")

// ------------------------------

func exit_program(msg string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, msg+"\n", args...)
	os.Exit(1)
}

// ------------------------------

func main() {
	var AWSRegion string = "us-east-1"
	var costReport costexplorer.GetCostAndUsageInput
	var AWSProfile string = "default"

	goopt.Summary = "Get AWS Usage costs"
	goopt.Parse(nil)

	if *selectedProfile != "" {
		AWSProfile = *selectedProfile
	}

	now := time.Now()
	period, err := ResolvePeriod(*selectedMonth, *selectedStart, *selectedEnd, now)
	if err != nil {
		exit_program("%v", err)
	}

	// Configure cost report
	costReport.Metrics = []string{"BlendedCost"}
	costReport.Granularity = "MONTHLY"
	costReport.GroupBy = []types.GroupDefinition{
		types.GroupDefinition{
			Type: "DIMENSION",
			Key:  aws.String("SERVICE"),
		},
	}
	costReport.TimePeriod = &types.DateInterval{
		Start: aws.String(period.Start.Format(dayLayout)),
		End:   aws.String(period.End.Format(dayLayout)),
	}

	// Populate AWS config with external config values
	AWSConfig, err := config.LoadDefaultConfig(context.TODO(),
		config.WithSharedConfigProfile(AWSProfile),
	)
	if err != nil {
		panic("configuration error, " + err.Error())
	}

	// Create a new client with provided config
	ce := costexplorer.NewFromConfig(AWSConfig, func(o *costexplorer.Options) {
		o.Region = AWSRegion
	})

	// Request the cost report
	CostAndUsageData, err := ce.GetCostAndUsage(context.TODO(), &costReport)
	if err != nil {
		exit_program("Unable to create cost report, %v", err)
	}

	fmt.Printf("\n%s\n\n", period.Header)

	// Sum each service's cost across every returned time period, so a
	// multi-month --start/--end range collapses into one combined report
	// instead of printing a separate, incorrectly-accumulated total per
	// period.
	serviceTotals := map[string]float64{}
	for _, result := range CostAndUsageData.ResultsByTime {
		for _, group := range result.Groups {
			service := group.Keys[0]
			for _, metric := range group.Metrics {
				amount, _ := strconv.ParseFloat(*metric.Amount, 64)
				serviceTotals[service] += amount
			}
		}
	}

	services := make([]string, 0, len(serviceTotals))
	for service := range serviceTotals {
		services = append(services, service)
	}
	sort.Strings(services)

	var costReportTotal float64
	for _, service := range services {
		amount := serviceTotals[service]
		fmt.Printf("%10.2f  %s\n", amount, service)
		costReportTotal += amount
	}
	fmt.Println("  ----------------------")
	fmt.Printf("%10.2f  Total\n\n", costReportTotal)

	if period.ShowEstimate {
		daysElapsed := now.Day()
		totalDays := daysInMonth(now.Year(), now.Month())
		fmt.Printf("%10.2f  Estimated Monthly Cost\n", (costReportTotal/float64(daysElapsed))*float64(totalDays))
	}
}
