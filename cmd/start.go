package main

import (
	"flag"
	"log"

	simpleratelimiter "github.com/tobyleye/simple-rate-limiter"
)

func main() {

	var serverUrl string
	var port string

	flag.StringVar(&serverUrl, "serverUrl", "", "enter a server url please")
	flag.StringVar(&port, "port", "", "enter a port to run server on")

	flag.Parse()

	if serverUrl == "" {
		log.Fatalln("redirect server url is required!")
	}

	simpleratelimiter.Start(serverUrl, port)
}
