package config

import (
	"os"
	"encoding/json"
)

func Read() (Config, error) {
	config := Config{}
	filePath, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}
	jsonData, err := os.ReadFile(filePath)
	if err != nil {
		return Config{}, err
	}
	err = json.Unmarshal(jsonData, &config)
	if err != nil{
		return Config{}, err
	}
	return config, nil
}

func (cfg *Config) SetUser(user string) error {
	cfg.CurrentUserName = user
	err := write(*cfg)
	if err != nil {
		return err
	}
	return nil
}