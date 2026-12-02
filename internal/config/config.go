package config

import (
	"encoding/json"
	"os"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

/*
Read ~/.gatorconfig.json
*/
func Read() (Config, error) {

	// get home-directory
	path, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}

	// retrieve contents
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	// identify Configs
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, err
	}

	return config, nil
}

/*
Set a user and write to the file (via write() func
*/
func (c Config) SetUser(name string) {
	c.CurrentUserName = name

	write("current_user_name", c.CurrentUserName)
}

/*
write contents to the file (key and value fields)
*/
func write(key string, value string) error {
	path, err := getConfigFilePath()
	if err != nil {
		return err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var obj map[string]string
	if err := json.Unmarshal(data, &obj); err != nil {
		return err
	}

	obj[key] = value

	out, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(path, out, 0644); err != nil {
		return err
	}

	return nil
}

func getConfigFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return home + "/" + configFileName, nil
}
