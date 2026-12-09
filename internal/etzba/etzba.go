package etzba

import "time"

type TestConfigSpecs struct {
	SubCommand    *string `json:"subCommand,omitempty"`
	GeneralConfig *string `json:"generalConfig,omitempty"`
	ExecutionFile *string `json:"executionFile,omitempty"`
	AuthFile      *string `json:"authFile,omitempty"`
	// CliArguments
	CliArguments CliArguments `json:"cliArguments,omitempty"`
}

type CliArguments struct {
	// Duration is the load test duration (given like 3s or 3m or 1h3m)
	Duration time.Duration `json:"duration,omitempty"`
	// OutputFile is the file path to export results
	OutputFile string `json:"output,omitempty"`
	// Rps are requests per second during the load test
	Rps int `json:"rps,omitempty"`
	// Workers are the amount of go routines running the load test which is similar to vitual users
	Workers int `json:"workers,omitempty"`
	// Verbose shows worker executions in terminal
	Verbose bool `json:"vebose,omitempty"`
}
