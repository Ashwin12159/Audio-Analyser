package handler
import (
	"fmt"
	"strconv"
	"strings"
	"time"

)

func ValidateDateRange(startDateStr, endDateStr string) error {
	splittedStringDateTime := strings.Split(startDateStr, "_")
	currentDate := time.Now().Format("20060102")

	startDate := splittedStringDateTime[0]
	endDate := strings.Split(endDateStr, "_")[0]


		startDateInt, err := strconv.Atoi(startDate)
		if err != nil {
			return fmt.Errorf("Error converting start date to int: %w", err)
		}
		endDateInt, err := strconv.Atoi(endDate)
		if err != nil {
			return fmt.Errorf("Error converting end date to int: %w", err)
		}
		if startDateInt-endDateInt != 0 {
			return fmt.Errorf("Please check the start and end dates\n")
		}
		currentDateInt, err := strconv.Atoi(currentDate)
		if err != nil {
			return fmt.Errorf("Error converting current date to int: %w", err)
		}
		if(endDateInt > currentDateInt) {
			return fmt.Errorf("End date cannot be greater than current date\n")
		}
		if(currentDateInt - startDateInt) > NumDaysLogsAvailable {
			return fmt.Errorf("Please check S3 bucket for the logs older than %d days\n", NumDaysLogsAvailable)
		}
		// if endTime-StartTime > 30 minutes, then return erro. check in time format HHMM
		startTimeStr := splittedStringDateTime[1]
		endTimeStr := strings.Split(endDateStr, "_")[1]
		startTimeInt, err := strconv.Atoi(startTimeStr)
		if err != nil {
			return fmt.Errorf("Error converting start time to int: %w", err)
		}
		endTimeInt, err := strconv.Atoi(endTimeStr)
		if err != nil {
			return fmt.Errorf("Error converting end time to int: %w", err)
		}
		if endTimeInt-startTimeInt > 30*60 {
			return fmt.Errorf("Please check the start and end times. Maximum allowed range is %d minutes\n", 30)
		}
	return nil
		
}