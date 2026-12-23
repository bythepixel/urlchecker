package config

import "os"

const (
	EnvGithubRepo   = "GITHUB_REPOSITORY"
	EnvSlackWebhook = "SLACK_WEBHOOK"

	// GitHub exposes every action input to the container as INPUT_<NAME>.
	EnvHeaderName  = "INPUT_HEADER_NAME"
	EnvHeaderValue = "INPUT_HEADER_VALUE"
)

var Debug = false

func init() {
	if os.Getenv("DEBUG") != "" {
		Debug = true
	}
}
