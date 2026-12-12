package main

import (
	"strings"
	"testing"
)

func TestChosenServerURLMustBeSafeToUse(t *testing.T) {
	// The provisioning portal writes /etc/xiaozhi/server.json, so the client
	// re-checks it before pointing the OTA client at it.
	usable := []string{
		"https://api.tenclass.net/xiaozhi/ota/",
		"https://xiaozhi.example.com/ota",
		"http://192.168.1.30:8003/xiaozhi/ota/",
		"http://10.0.0.5/ota",
		"http://127.0.0.1:8989/xiaozhi/ota/",
		"http://localhost:8989/xiaozhi/ota/",
	}
	for _, value := range usable {
		if !validServerURL(value) {
			t.Fatalf("validServerURL(%q) refused a usable endpoint", value)
		}
	}
	// Plain http to a public host would send the activation token in the clear.
	unusable := []string{
		"",
		"   ",
		"api.tenclass.net/xiaozhi/ota/",
		"ftp://api.tenclass.net/xiaozhi/ota/",
		"ws://api.tenclass.net/xiaozhi/ota/",
		"https://",
		"https://user:secret@api.tenclass.net/ota",
		"http://api.tenclass.net/xiaozhi/ota/",
		"http://xiaozhi.example.com/ota",
		"https://api.tenclass.net/o ta",
		"https://" + strings.Repeat("a", 250) + ".example.com/ota",
	}
	for _, value := range unusable {
		if validServerURL(value) {
			t.Fatalf("validServerURL(%q) accepted an unsafe endpoint", value)
		}
	}
}
