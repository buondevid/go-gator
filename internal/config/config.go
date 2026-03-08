package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

/*
Export a Config struct that represents the JSON file structure, including struct tags.
Export a Read function that reads the JSON file found at ~/.gatorconfig.json and returns a Config struct. It should read the file from the HOME directory, then decode the JSON string into a new Config struct. I used os.UserHomeDir to get the location of HOME.
Export a SetUser method on the Config struct that writes the config struct to the JSON file after setting the current_user_name field.
*/
var homeDir, err = os.UserHomeDir()
var configPath = filepath.Join(homeDir, ".gatorconfig.json")

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUsername string `json:"current_username"`
}

func (c *Config) SetUser(username string) {
	c.CurrentUsername = username
	data, err := json.Marshal(c)

	if err != nil {
		log.Fatalf("Failed to marshal config: %v", err)
	}
	if err := os.WriteFile(configPath, data, 0600); err != nil {
		log.Fatalf("Failed to write config file: %v", err)
	}
}

func Read() Config {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		panic("could not get home directory: " + err.Error())
	}

	configPath := filepath.Join(homeDir, ".gatorconfig.json")

	data, err := os.ReadFile(configPath)
	if err != nil {
		panic("could not read config file: " + err.Error())
	}

	var cfg Config
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		log.Fatal("Couldn't generate a config" + err.Error())
	}

	return cfg
}

func main() {

}
