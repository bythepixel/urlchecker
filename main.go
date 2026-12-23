package main

import (
	"flag"
	"log"
	"os"
	"strings"
	"time"

	"github.com/bythepixel/urlchecker/pkg/checker"
	"github.com/bythepixel/urlchecker/pkg/client"
	"github.com/bythepixel/urlchecker/pkg/config"
	"github.com/bythepixel/urlchecker/pkg/slack"
)

func main() {
	// A Slack Webhook must be specified as an environment variable.
	webhook := os.Getenv(config.EnvSlackWebhook)
	if webhook == "" {
		log.Fatalf("Missing '%s' Environment Variable", config.EnvSlackWebhook)
	}
	slack := slack.SlackClient{
		Webhook: webhook,
	}

	// A filename must be specified for the program to read.
	var filename string
	flag.StringVar(&filename, "filename", "", "JSON File with paths")

	// A hostname must be specified since this may be used in different
	// environments.
	var hostname string
	flag.StringVar(&hostname, "hostname", "", "Hostname of website")

	var protocol string
	flag.StringVar(&protocol, "protocol", "https", "Protocol to use")

	var workers int
	flag.IntVar(&workers, "workers", 5, "Number of concurrent workers")

	var sleepFlag int
	flag.IntVar(&sleepFlag, "sleep", 0, "Number of seconds to sleep between requests")

	flag.Parse()
	if filename == "" {
		log.Fatal("Missing filename flag")
	}
	if hostname == "" {
		log.Fatal("Missing hostname flag")
	}

	// The header is read from the environment instead of a flag to keep its
	// value, usually a secret, out of the process arguments.
	headerName := strings.TrimSpace(os.Getenv(config.EnvHeaderName))
	headerValue := strings.TrimSpace(os.Getenv(config.EnvHeaderValue))
	if (headerName == "") != (headerValue == "") {
		log.Fatal("header_name and header_value must be set together")
	}
	if headerName != "" {
		client.SetHeader(hostname, headerName, headerValue)
		log.Printf("Sending the %s header to %s\n", headerName, hostname)
	}

	// Attempt to read the file specified.
	log.Printf("Reading %s...\n", filename)

	sleep := time.Duration(sleepFlag)

	// Attempt to parse the file content as JSON.
	checker.Check(filename, protocol, hostname, slack, workers, sleep)
}
