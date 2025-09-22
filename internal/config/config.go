package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"sync"
)

// Config holds the configuration settings for the proxy
type Config struct {
	ProxyPort int    `json:"proxy_port"`
	WebPort   int    `json:"web_port"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	mu        sync.RWMutex
}

// LoadConfig loads the configuration from a JSON file and applies overrides from environment variables.
func LoadConfig(filename string) (*Config, error) {
	// Default configuration values
	cfg := &Config{
		ProxyPort: 1080,
		WebPort:   8080,
		Username:  "admin",
		Password:  "password", // Default password, should be overridden in production
	}

	// Try to load configuration from the provided file
	file, err := os.ReadFile(filename)
	if err == nil {
		// Parse JSON into the Config struct
		if err := json.Unmarshal(file, cfg); err != nil {
			return nil, fmt.Errorf("failed to unmarshal config file: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Override values with environment variables if they exist
	if port := os.Getenv("PROXY_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.ProxyPort = p
		} else {
			return nil, fmt.Errorf("invalid PROXY_PORT environment variable")
		}
	}

	if port := os.Getenv("WEB_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.WebPort = p
		} else {
			return nil, fmt.Errorf("invalid WEB_PORT environment variable")
		}
	}

	if user := os.Getenv("ADMIN_USERNAME"); user != "" {
		cfg.Username = user
	}

	if pass := os.Getenv("ADMIN_PASSWORD"); pass != "" {
		cfg.Password = pass
	}

	return cfg, nil
}

// Save writes the current configuration to a JSON file
func (c *Config) Save(filename string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Marshal the config struct to JSON format with indentation
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config to JSON: %w", err)
	}

	// Write to the file with secure permissions
	if err := os.WriteFile(filename, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// UpdateCredentials updates the stored username and password with the provided values
func (c *Config) UpdateCredentials(newUser, newPass string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Username = newUser
	c.Password = newPass
}

// ValidateCredentials checks if the provided username and password match the stored ones
func (c *Config) ValidateCredentials(user, pass string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Username == user && c.Password == pass
}
