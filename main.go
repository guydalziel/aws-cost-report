package main

import (
	"context"
	"fmt"
	"os"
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

	rows, costReportTotal := summarize(CostAndUsageData.ResultsByTime)
	for _, row := range rows {
		fmt.Printf("%10.2f  %s\n", row.Amount, row.Service)
	}
	fmt.Println("  ----------------------")
	fmt.Printf("%10.2f  Total\n\n", costReportTotal)

	if period.ShowEstimate {
		daysElapsed := now.Day()
		totalDays := daysInMonth(now.Year(), now.Month())
		fmt.Printf("%10.2f  Estimated Monthly Cost\n", (costReportTotal/float64(daysElapsed))*float64(totalDays))
	}
}
