package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer/types"
	"github.com/droundy/goopt"
)

var selectedProfile = goopt.String([]string{"-p", "--profile"}, "", "Set the AWS profile to use")

// ------------------------------

type CostReportDate struct {
	year  int
	month time.Month
}

// ------------------------------

func (s *CostReportDate) Format() string {
	return fmt.Sprintf("%d-%02d-01", s.year, int(s.month))
}

func Date(year, month, day int) time.Time {
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}

func exit_program(msg string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, msg+"\n", args...)
	os.Exit(1)
}

// ------------------------------

func main() {
	var AWSRegion string = "us-east-1"
	var costReportTotal float64
	var costReport costexplorer.GetCostAndUsageInput
	var AWSProfile string = "default"

	goopt.Summary = "Get AWS Usage costs"
	goopt.Parse(nil)

	if *selectedProfile != "" {
		AWSProfile = *selectedProfile
	}

	// Create a Time object for the 1st of the current month
	DateNow := time.Date(time.Now().Year(), time.Now().Month(), 01, 00, 00, 00, 0, time.UTC)

	// Create a Time object 1 month ahead
	DateNext := DateNow.AddDate(0, 1, 0)

	iDayToday := time.Now().Day()
	iDaysThisMonth := Date(DateNext.Year(), int(DateNext.Month()), 0).Day()

	CostReportStart := CostReportDate{DateNow.Year(), DateNow.Month()}
	CostReportEnd := CostReportDate{DateNext.Year(), DateNext.Month()}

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
		Start: aws.String(CostReportStart.Format()),
		End:   aws.String(CostReportEnd.Format()),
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

	fmt.Printf("\nAWS Monthly Cost and Usage Report - %s %d\n\n", DateNow.Month(), DateNow.Year())

	// Process returned data
	for _, costReport := range CostAndUsageData.ResultsByTime {
		for _, CostGroup := range costReport.Groups {
			for _, CostMetrics := range CostGroup.Metrics {
				CostAmount, _ := strconv.ParseFloat(*CostMetrics.Amount, 32)
				fmt.Printf("%10.2f", CostAmount)
				costReportTotal += CostAmount
			}
			fmt.Printf("  %s\n", CostGroup.Keys[0])
		}
		fmt.Println("  ----------------------")
		fmt.Printf("%10.2f  Total\n\n", costReportTotal)
	}

	fmt.Printf("%10.2f  Estimated Monthly Cost\n", (costReportTotal/float64(iDayToday))*float64(iDaysThisMonth))
}
