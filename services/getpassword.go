package services

import "encoding/base64"

func GetPassword(shortCode string, passkey string, timeStamp string) string {
	return base64.StdEncoding.EncodeToString([]byte(shortCode + passkey + timeStamp))
}
