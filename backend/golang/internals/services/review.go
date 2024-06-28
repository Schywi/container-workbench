package services

import (

	"time"
)

func NextDateReviewAlgorithm() (string, error){
  days := 2
  nextDate := time.Now().AddDate(0, 0, days).Format("YYYY-MM-DD")
  return nextDate, nil
}