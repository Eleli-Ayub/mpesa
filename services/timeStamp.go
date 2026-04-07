package services

import "time"

func GetTimeStamp() string {
	timestamp := time.Now()
	return timestamp.Format("2006010215045")

}
