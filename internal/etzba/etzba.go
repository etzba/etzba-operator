package etzba

import "time"

type TestConfigSpecs struct {
	// SubCommand is a etz subcommand. It can be pg, api or other sub commands mentioned in https://etzba.com under command and arguments section.
	SubCommand *string `json:"subCommand,omitempty"`
	// GeneralConfig is etz general configuration file. When added, etz command will contain --config=filename. General config files in etz, should
	// not have a subcommand and executed like `etz --config=filename`. The file should be taken from kubernetes configMap
	// and follow the filename path from the volume that is mounted to the job
	GeneralConfig *string `json:"generalConfig,omitempty"`
	// ExecFile is etz execution file. When added, etz command will contain --exec=filename. The file should be taken from kubernetes configMap
	// and follow the filename path from the volume that is mounted to the job
	ExecFile *string `json:"executionFile,omitempty"`
	// AuthFile is additional authentication file. When added, etz command will contain --auth=filename
	AuthFile *string `json:"authFile,omitempty"`
	// CliArguments are etz cli arguments that can run directly from command line interface
	CliArguments CliArguments `json:"cliArguments,omitempty"`
}

// CliArguments are etz cli arguments that can be set via command line interface. To read more about options and how to use it
// go to https://etzba.com
type CliArguments struct {
	// Checks added a string to command line and should be in a specific syntax. Please read more in https://etzba.com how to add checks from terminal
	Checks string `json:"checks,omitempty"`
	// Duration is the load test duration (given like 3s or 3m or 1h3m)
	Duration time.Duration `json:"duration,omitempty"`
	// File is a file located in the file system to upload to web service or a .sql file with a query inside to execute inside a database
	File string `json:"file,omitempty"`
	// Method is a http method
	Method string `json:"method,omitempty"`
	// OutputFile is the file path to export results
	OutputFile string `json:"output,omitempty"`
	// Payload is a raw json string to add to a http request
	Payload string `json:"payload,omitempty"`
	// Query is a raw sql query
	Query string `json:"query,omitempty"`
	// Rps are requests per second during the load test
	Rps int `json:"rps,omitempty"`
	// Url is an http service URL
	Url string `json:"url,omitempty"`
	// Workers are the amount of go routines running the load test which is similar to vitual users
	Workers int `json:"workers,omitempty"`
	// Verbose shows worker executions in terminal
	Verbose bool `json:"vebose,omitempty"`
}
