package config

import (
	"gopkg.in/ini.v1"
)

type ServerConfig struct {
	HTTPPort int
}

type DatabaseConfig struct {
	Path string
}

type DispatchConfig struct {
	Interval int
}

type UploadConfig struct {
	Dir string
}

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Dispatch DispatchConfig
	Upload   UploadConfig
}

func Load(path string) (*Config, error) {
	cfg, err := ini.Load(path)
	if err != nil {
		return nil, err
	}

	return &Config{
		Server: ServerConfig{
			HTTPPort: cfg.Section("server").Key("http_port").MustInt(8080),
		},
		Database: DatabaseConfig{
			Path: cfg.Section("database").Key("path").MustString("./data/dispatch.db"),
		},
		Dispatch: DispatchConfig{
			Interval: cfg.Section("dispatch").Key("interval").MustInt(5),
		},
		Upload: UploadConfig{
			Dir: cfg.Section("upload").Key("dir").MustString("./uploads"),
		},
	}, nil
}
