package config

import (
	"io/ioutil"
	"time"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Server Server `yaml:"server"`
	Redis  Redis  `yaml:"redis"`
	Pulsar Pulsar `yaml:"pulsar"`
	APIs   APIs   `yaml:"apis"`
	Rule   Rule   `yaml:"rule"`
}

type Server struct {
	Port            int           `yaml:"port"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout"`
}

type Redis struct {
	Addr string `yaml:"addr"`
}

type Pulsar struct {
	URL   string `yaml:"url"`
	Topic string `yaml:"topic"`
}

type APIs struct {
	Intelligence string `yaml:"intelligence"`
	Clickhouse   string `yaml:"clickhouse"`
	PayloadRule  string `yaml:"payload_rule"`
}

type Rule struct {
	ConfigPath string `yaml:"config_path"`
}

func Load(path string) (*Config, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
