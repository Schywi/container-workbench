package services

import (
	"time"
)

func NextDateReviewAlgorithm() (string, error){
  days := 2
  nextDate := time.Now().AddDate(0, 0, days).Format("2006-01-02")
  return nextDate, nil
}