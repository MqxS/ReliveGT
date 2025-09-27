package util

import "time"

func GetCurrentTimestamp() int64 {
	return time.Now().Unix()
}
