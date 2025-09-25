package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func NewConfig() (*Config, error) {

	file, err := os.Open(getConfigFilePath())
	if err != nil {
		return &Config{}, err
	}
	defer file.Close()

	config := &Config{}
	decoder := json.NewDecoder(file)
	err = decoder.Decode(config)
	if err != nil {
		return &Config{}, err
	}
	return config, nil

}
func write(cfg Config) error {
	file, err := os.Create(getConfigFilePath())
	if err != nil {
		return err
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	err = encoder.Encode(cfg)
	if err != nil {
		return err
	}
	return nil
}

func (c *Config) SetCurrentUserName(userName string) error {
	c.CurrentUserName = userName
	return write(*c)
}

func getConfigFilePath() string {
	homedir, _ := os.UserHomeDir()
	return filepath.Join(homedir, configFileName)
}
