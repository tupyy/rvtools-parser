package config

import "github.com/creasty/defaults"

type Configuration struct {
	Parser Parser `default:""`
	S3     S3     `default:""`

	LogFormat string `default:"console"`
	LogLevel  string `default:"info"`
}

type Parser struct {
	Version           string `default:"dev"`
	OpaPoliciesFolder string `default:"./policies"`
	DataFolder        string
}

type S3 struct {
	ClientID     string
	ClientSecret string
	Endpoint     string
}

func New() *Configuration {
	cfg := &Configuration{}
	defaults.MustSet(cfg)
	return cfg
}
