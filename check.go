package main

import (
	"fmt"
	"net"
	"time"
)

func Check(domain string, port string) string {
	address := domain + ":" + port
	timeout := time.Duration(5 * time.Second)
	connection, err := net.DialTimeout("tcp", address, timeout)
	var status string

	if err != nil {
		status = fmt.Sprintf("%s is down, Error: %s", domain, err)
	} else {
		status = fmt.Sprintf("%s is up,\nFrom: %s \nTo: %s", domain, connection.LocalAddr(), connection.RemoteAddr())
	}
	return status
}
