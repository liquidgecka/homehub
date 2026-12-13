// Copyright 2026 - Brady Catherman
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package config

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

var (
	// activeConfigPath stores the path of the currently loaded config file.
	// This is set by LoadConfig and used by SaveConfig.
	activeConfigPath string

	osUserHomeDir = os.UserHomeDir
)

// GetDefaultConfigPath returns the default path for the configuration file
// adhering to the XDG Base Directory specification (~/.config/homehub/config.toml),
// with backward compatibility for legacy ~/.local/homehub/config.toml.
func GetDefaultConfigPath() string {
	homeDir, err := osUserHomeDir()
	if err != nil && homeDir == "" {
		homeDir = os.Getenv("HOME")
	}

	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" && homeDir != "" {
		configDir = filepath.Join(homeDir, ".config")
	}

	if configDir != "" {
		stdPath := filepath.Join(configDir, "homehub", "config.toml")
		if _, err := os.Stat(stdPath); err == nil {
			return stdPath
		}
		// Fallback check for legacy path ~/.local/homehub/config.toml
		if homeDir != "" {
			legacyPath := filepath.Join(
				homeDir, ".local", "homehub", "config.toml",
			)
			if _, err := os.Stat(legacyPath); err == nil {
				return legacyPath
			}
		}
		return stdPath
	}
	return "config.toml"
}

// Config holds all application configuration settings.
type Config struct {
	App           AppConfig           `toml:"app"`
	LocalPhotos   LocalPhotosConfig   `toml:"local_photos"`
	Google        GoogleConfig        `toml:"google"`
	OpenWeather   OpenWeatherConfig   `toml:"openweathermap"`
	Shopping      ShoppingConfig      `toml:"shopping"`
	Finance       FinanceConfig       `toml:"finance"`
	DPMS          DPMSConfig          `toml:"dpms"`
	Security      SecurityConfig      `toml:"security"`
	HomeAssistant HomeAssistantConfig `toml:"homeassistant"`
	Logging       LoggingConfig       `toml:"logging"`
	Database      DatabaseConfig      `toml:"database"`
}

// HomeAssistantConfig holds Home Assistant integration settings.
type HomeAssistantConfig struct {
	URL                   string                    `toml:"url"`
	Token                 string                    `toml:"token"`
	TLSInsecureSkipVerify bool                      `toml:"tls_insecure_skip_verify"`
	TLSCACert             string                    `toml:"tls_ca_cert"`
	TLSClientCert         string                    `toml:"tls_client_cert"`
	TLSClientKey          string                    `toml:"tls_client_key"`
	Entities              []HomeAssistantEntitySpec `toml:"entity"`
	MQTT                  HomeAssistantMQTTConfig   `toml:"mqtt"`
}

// TLSOptions returns the TLS settings for Home Assistant REST/WebSocket calls.
func (c HomeAssistantConfig) TLSOptions() TLSOptions {
	return TLSOptions{
		InsecureSkipVerify: c.TLSInsecureSkipVerify,
		CACert:             c.TLSCACert,
		ClientCert:         c.TLSClientCert,
		ClientKey:          c.TLSClientKey,
	}
}

// HomeAssistantEntitySpec configures a Home Assistant entity tile on the
// touchscreen Smart Home tab.
type HomeAssistantEntitySpec struct {
	EntityID string `toml:"entity_id"`
	Name     string `toml:"name"`
	Icon     string `toml:"icon"`
}

// HomeAssistantMQTTConfig holds MQTT Discovery settings for Home Assistant.
type HomeAssistantMQTTConfig struct {
	Enabled               bool   `toml:"enabled"`
	Host                  string `toml:"host"`
	Port                  int    `toml:"port"`
	Username              string `toml:"username"`
	Password              string `toml:"password"`
	TLS                   bool   `toml:"tls"`
	TLSInsecureSkipVerify bool   `toml:"tls_insecure_skip_verify"`
	TLSCACert             string `toml:"tls_ca_cert"`
	TLSClientCert         string `toml:"tls_client_cert"`
	TLSClientKey          string `toml:"tls_client_key"`
	DiscoveryPrefix       string `toml:"discovery_prefix"`
	TopicPrefix           string `toml:"topic_prefix"`
	DeviceID              string `toml:"device_id"`
	DeviceName            string `toml:"device_name"`
}

// TLSOptions returns the TLS settings for the Home Assistant MQTT client.
func (c HomeAssistantMQTTConfig) TLSOptions() TLSOptions {
	return TLSOptions{
		Enabled:            c.TLS,
		InsecureSkipVerify: c.TLSInsecureSkipVerify,
		CACert:             c.TLSCACert,
		ClientCert:         c.TLSClientCert,
		ClientKey:          c.TLSClientKey,
	}
}

// AppConfig holds general application settings.
type AppConfig struct {
	IdleTimeoutMinutes          int    `toml:"idle_timeout_minutes"`
	WebServerPort               int    `toml:"web_server_port"`
	WebServerListenAddress      string `toml:"web_server_listen_address"`
	WeatherUnits                string `toml:"weather_units"`
	IconsDirectory              string `toml:"icons_directory"`
	HideMouseCursorOnX11Startup bool   `toml:"hide_mouse_cursor_on_x11_startup"`
	WebTemplatesDirectory       string `toml:"web_templates_directory"`
	OnscreenKeyboardCommand     string `toml:"onscreen_keyboard_command"`
	APIToken                    string `toml:"api_token"`
}

// LocalPhotosConfig holds settings for the local photo viewer.
type LocalPhotosConfig struct {
	Directory               string `toml:"directory"`
	RotationIntervalSeconds int    `toml:"rotation_interval_seconds"`
}

// GoogleConfig holds Google API related settings.
type GoogleConfig struct {
	ServiceAccountKeyFile string               `toml:"service_account_key_file"`
	Calendar              GoogleCalendarConfig `toml:"calendar"`
}

// GoogleCalendarConfig holds Google Calendar specific settings.
type GoogleCalendarConfig struct {
	CalendarIDs            []string `toml:"calendar_ids"`
	CalendarRefreshMinutes int      `toml:"calendar_refresh_minutes"`
	TimeFormat             string   `toml:"time_format"`
}

// OpenWeatherConfig holds OpenWeatherMap specific settings.
type OpenWeatherConfig struct {
	APIKey         string `toml:"api_key"`
	Location       string `toml:"location"`
	RefreshMinutes int    `toml:"refresh_minutes"`
	ImageCacheDir  string `toml:"image_cache_dir"`
}

// ShoppingConfig holds shopping list specific settings.
type ShoppingConfig struct {
	Store         []StoreConfig     `toml:"store"`
	LogoDirectory string            `toml:"logo_directory"`
	GoogleTasks   GoogleTasksConfig `toml:"google_tasks"`
}

// GoogleTasksConfig holds the configuration for Google Tasks integration.
type GoogleTasksConfig struct {
	Enabled        bool              `toml:"enabled"`
	RefreshMinutes int               `toml:"refresh_minutes"`
	ListMapping    map[string]string `toml:"list_mapping"`
}

// StoreConfig defines settings for a single shopping store.
type StoreConfig struct {
	Name     string `toml:"name"`
	Icon     string `toml:"icon"` // Path to icon file or icon name
	Disabled bool   `toml:"disabled,omitempty"`
}

// FinanceConfig holds financial ledger specific settings.
type FinanceConfig struct {
	CurrencyUnit string `toml:"currency_unit"` // e.g., "USD", "EUR"
}

// DPMSConfig holds DPMS specific settings.
type DPMSConfig struct {
	OnPeriods            [][2]string `toml:"on_periods"`
	OnCommand            []string    `toml:"on_command"`
	OffCommand           []string    `toml:"off_command"`
	CheckIntervalSeconds int         `toml:"check_interval_seconds"`
}

// SecurityConfig holds the configuration for the security camera view.
type SecurityConfig struct {
	Camera      []CameraConfig    `toml:"camera"`
	FrigateMQTT FrigateMqttConfig `toml:"frigate_mqtt"`
}

// FrigateMqttConfig holds MQTT broker details.
type FrigateMqttConfig struct {
	Host                  string `toml:"host"`
	Port                  int    `toml:"port"`
	Username              string `toml:"username"`
	Password              string `toml:"password"`
	TLS                   bool   `toml:"tls"`
	TLSInsecureSkipVerify bool   `toml:"tls_insecure_skip_verify"`
	TLSCACert             string `toml:"tls_ca_cert"`
	TLSClientCert         string `toml:"tls_client_cert"`
	TLSClientKey          string `toml:"tls_client_key"`
}

// TLSOptions returns the TLS settings for the Frigate MQTT listener.
func (c FrigateMqttConfig) TLSOptions() TLSOptions {
	return TLSOptions{
		Enabled:            c.TLS,
		InsecureSkipVerify: c.TLSInsecureSkipVerify,
		CACert:             c.TLSCACert,
		ClientCert:         c.TLSClientCert,
		ClientKey:          c.TLSClientKey,
	}
}

// CameraConfig holds the configuration for a single camera.
type CameraConfig struct {
	Name                  string `toml:"name"`
	Type                  string `toml:"type"`
	URL                   string `toml:"url"`
	Refresh               string `toml:"refresh"`
	Username              string `toml:"username"`
	Password              string `toml:"password"`
	TLSInsecureSkipVerify bool   `toml:"tls_insecure_skip_verify"`
	TLSCACert             string `toml:"tls_ca_cert"`
	TLSClientCert         string `toml:"tls_client_cert"`
	TLSClientKey          string `toml:"tls_client_key"`
}

// TLSOptions returns the TLS settings for HTTPS camera requests.
func (c CameraConfig) TLSOptions() TLSOptions {
	return TLSOptions{
		InsecureSkipVerify: c.TLSInsecureSkipVerify,
		CACert:             c.TLSCACert,
		ClientCert:         c.TLSClientCert,
		ClientKey:          c.TLSClientKey,
	}
}

// LoggingConfig holds settings for log file output and auto-rotation.
type LoggingConfig struct {
	// Directory for log files (default: ~/.local/state/homehub/logs)
	Directory string `toml:"directory"`
	// Location is an alias for directory
	Location string `toml:"location"`
	// Rotation interval/size (e.g. "10M", "10MB", default: 10M)
	RotationInterval string `toml:"rotation_interval"`
	// Rotation size in MB (default: 10)
	RotationSizeMB int `toml:"rotation_size_mb"`
	// Number of rotated log files to retain (default: 10)
	RetentionCount int `toml:"retention_count"`
	// Alias for retention_count
	MaxBackups int `toml:"max_backups"`
	// Name of the active log file (default: homehub.log)
	Filename string `toml:"filename"`
	// Enable debug logging
	Debug bool `toml:"debug"`
	// Log level (e.g. "debug", "info")
	Level string `toml:"level"`
}

// DatabaseConfig holds settings for database file and automated backups.
type DatabaseConfig struct {
	// Directory for backup zip files (default: ~/.local/share/homehub/backups)
	BackupDirectory string `toml:"backup_directory"`
	// Backup interval in hours (default: 24)
	BackupIntervalHours int `toml:"backup_interval_hours"`
	// Number of days to retain backup files (default: 30)
	BackupRetentionDays int `toml:"backup_retention_days"`
	// Enabled controls whether scheduled backups run (default: true)
	BackupEnabled *bool `toml:"backup_enabled,omitempty"`
}

// IsBackupEnabled returns true if scheduled backups are enabled
// (default: true).
func (d DatabaseConfig) IsBackupEnabled() bool {
	if d.BackupEnabled == nil {
		return true
	}
	return *d.BackupEnabled
}

// AccountConfig defines settings for a single financial account/person.
type AccountConfig struct {
	ID             int     `toml:"id"` // Added for database integration
	Name           string  `toml:"name"`
	InitialBalance float64 `toml:"initial_balance"`
	CurrentBalance float64 `toml:"current_balance"`
}

var _typedCfg Config // Stores the typed configuration

// DefaultConfig returns a Config struct initialized with default values.
func DefaultConfig() Config {
	return Config{
		App: AppConfig{
			IdleTimeoutMinutes:          5,
			WebServerPort:               8080,
			WebServerListenAddress:      "0.0.0.0",
			WeatherUnits:                "imperial",
			IconsDirectory:              "/usr/share/homehub/icons",
			HideMouseCursorOnX11Startup: false,
			WebTemplatesDirectory:       "/usr/share/homehub/web_templates",
			OnscreenKeyboardCommand:     "",
		},
		LocalPhotos: LocalPhotosConfig{
			Directory: filepath.Join(
				os.Getenv("HOME"), ".local", "share", "homehub", "photos",
			),
			RotationIntervalSeconds: 10,
		},
		Google: GoogleConfig{
			Calendar: GoogleCalendarConfig{
				TimeFormat:             "3 PM",
				CalendarRefreshMinutes: 5,
			},
		},
		OpenWeather: OpenWeatherConfig{
			APIKey:         "YOUR_OPENWEATHERMAP_API_KEY",
			Location:       "London,UK",
			RefreshMinutes: 15,
			ImageCacheDir: filepath.Join(
				os.Getenv("HOME"), ".cache", "homehub", "weather_photos",
			),
		},
		Shopping: ShoppingConfig{
			LogoDirectory: "/usr/share/homehub/icons",
			GoogleTasks: GoogleTasksConfig{
				RefreshMinutes: 5,
			},
		},
		DPMS: DPMSConfig{
			OnPeriods: [][2]string{{"07:00", "22:00"}},
			OnCommand: []string{
				"xset", "-display", ":0", "dpms", "force", "on",
			},
			OffCommand: []string{
				"xset", "-display", ":0", "dpms", "force", "off",
			},
			CheckIntervalSeconds: 15,
		},
		HomeAssistant: HomeAssistantConfig{
			MQTT: HomeAssistantMQTTConfig{
				DiscoveryPrefix: "homeassistant",
				TopicPrefix:     "homehub",
				DeviceID:        "homehub",
				DeviceName:      "HomeHub",
			},
		},
		Logging: LoggingConfig{
			Directory: filepath.Join(
				os.Getenv("HOME"), ".local", "state", "homehub", "logs",
			),
			RotationSizeMB: 10,
			RetentionCount: 10,
			Filename:       "homehub.log",
		},
		Database: DatabaseConfig{
			BackupDirectory: filepath.Join(
				os.Getenv("HOME"), ".local", "share", "homehub", "backups",
			),
			BackupIntervalHours: 24,
			BackupRetentionDays: 30,
		},
	}
}

// LoadConfig reads the configuration from the specified TOML file.
func LoadConfig(configPath string) error {
	_typedCfg = DefaultConfig() // Initialize with defaults
	f, err := os.Open(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf(
				"Config file '%s' not found. Using default config.",
				configPath,
			)
			// Store the path even if it doesn't exist yet
			activeConfigPath = configPath
			return err
		}
		return err
	}
	defer f.Close()

	meta, err := toml.NewDecoder(f).Decode(&_typedCfg)
	if err != nil {
		return err
	}
	if undecodedKeys := meta.Undecoded(); len(undecodedKeys) > 0 {
		return fmt.Errorf("unknown config fields: %v", undecodedKeys)
	}

	// On successful load, store the path.
	activeConfigPath = configPath
	return nil
}

// SaveConfig writes the given configuration to the active config file path
// and updates the in-memory global config.
var SaveConfig = func(cfg *Config) error {
	// Update _typedCfg with the new values. This is the authoritative state.
	_typedCfg = *cfg

	// Ensure activeConfigPath is not empty
	if activeConfigPath == "" {
		return fmt.Errorf("config file path is not set, cannot save config")
	}

	// Only write to disk if not running in a test environment
	if flag.Lookup("test.v") == nil {
		// Ensure the directory exists
		dir := filepath.Dir(activeConfigPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf(
				"unable to create config directory '%s': %w", dir, err,
			)
		}

		f, err := os.OpenFile(
			activeConfigPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644,
		)
		if err != nil {
			return fmt.Errorf(
				"unable to open config file for writing: %w", err,
			)
		}
		defer f.Close()

		if err := toml.NewEncoder(f).Encode(_typedCfg); err != nil {
			return fmt.Errorf("unable to encode config to TOML: %w", err)
		}
	} else {
		log.Printf("SaveConfig: Skipping disk write in test environment.")
	}

	return nil
}

// GetConfig returns the loaded configuration.
func GetConfig() *Config {
	return &_typedCfg
}

// SetMockConfig sets the global configuration for testing purposes.
func SetMockConfig(mockConfig Config) func() {
	originalConfig := _typedCfg
	_typedCfg = mockConfig
	return func() {
		_typedCfg = originalConfig
	}
}

// ResolveHomeAssistantMQTT returns the effective Home Assistant MQTT
// configuration, falling back to [security.frigate_mqtt] connection settings
// when [homeassistant.mqtt] host is unset.
func (c *Config) ResolveHomeAssistantMQTT() HomeAssistantMQTTConfig {
	var res HomeAssistantMQTTConfig
	if c != nil {
		res = c.HomeAssistant.MQTT
		if res.Host == "" && c.Security.FrigateMQTT.Host != "" {
			res.Host = c.Security.FrigateMQTT.Host
			if res.Port == 0 {
				res.Port = c.Security.FrigateMQTT.Port
			}
			if res.Username == "" {
				res.Username = c.Security.FrigateMQTT.Username
			}
			if res.Password == "" {
				res.Password = c.Security.FrigateMQTT.Password
			}
			if !res.TLS {
				res.TLS = c.Security.FrigateMQTT.TLS
			}
			if !res.TLSInsecureSkipVerify {
				res.TLSInsecureSkipVerify = c.Security.FrigateMQTT.TLSInsecureSkipVerify
			}
			if res.TLSCACert == "" {
				res.TLSCACert = c.Security.FrigateMQTT.TLSCACert
			}
			if res.TLSClientCert == "" {
				res.TLSClientCert = c.Security.FrigateMQTT.TLSClientCert
			}
			if res.TLSClientKey == "" {
				res.TLSClientKey = c.Security.FrigateMQTT.TLSClientKey
			}
		}
	}
	if res.Port == 0 {
		if res.TLSOptions().IsEnabled() {
			res.Port = 8883
		} else {
			res.Port = 1883
		}
	}
	if res.DiscoveryPrefix == "" {
		res.DiscoveryPrefix = "homeassistant"
	}
	if res.TopicPrefix == "" {
		res.TopicPrefix = "homehub"
	}
	if res.DeviceID == "" {
		res.DeviceID = "homehub"
	}
	if res.DeviceName == "" {
		res.DeviceName = "HomeHub"
	}
	return res
}

func ValidateConfig() error {
	config := GetConfig()

	if config.App.IdleTimeoutMinutes == 0 {
		return fmt.Errorf(
			"app.idle_timeout_minutes cannot be 0. " +
				"Please set a value in config.toml",
		)
	}

	if config.LocalPhotos.Directory == "" {
		return fmt.Errorf(
			"local_photos.directory must be configured in config.toml",
		)
	}

	if config.Google.Calendar.CalendarRefreshMinutes == 0 {
		return fmt.Errorf(
			"google.calendar.calendar_refresh_minutes cannot be 0. " +
				"Please set a value in config.toml",
		)
	}

	if len(config.Google.Calendar.CalendarIDs) == 0 {
		return fmt.Errorf(
			"google.calendar.calendar_ids must be specified in config.toml",
		)
	}

	// Basic validation: Check if API keys are still placeholders
	if config.OpenWeather.APIKey == "YOUR_OPENWEATHERMAP_API_KEY" ||
		config.OpenWeather.APIKey == "" {
		return fmt.Errorf("OpenWeatherMap API Key is not configured")
	}
	if config.OpenWeather.Location == "" ||
		config.OpenWeather.Location == "London,UK" {
		log.Println(
			"Warning: OpenWeatherMap location is default 'London,UK'.",
		)
	}

	for _, camera := range config.Security.Camera {
		if camera.Type == "" {
			return fmt.Errorf(
				"camera '%s' must have a type specified", camera.Name,
			)
		}
	}

	if config.HomeAssistant.URL != "" && config.HomeAssistant.Token == "" {
		return fmt.Errorf(
			"homeassistant.token must be configured when " +
				"homeassistant.url is set",
		)
	}

	if _, err := config.HomeAssistant.TLSOptions().BuildTLSConfig(); err != nil {
		return fmt.Errorf("homeassistant TLS config error: %w", err)
	}
	if _, err := config.Security.FrigateMQTT.TLSOptions().BuildTLSConfig(); err != nil {
		return fmt.Errorf("security.frigate_mqtt TLS config error: %w", err)
	}
	if _, err := config.ResolveHomeAssistantMQTT().TLSOptions().BuildTLSConfig(); err != nil {
		return fmt.Errorf("homeassistant.mqtt TLS config error: %w", err)
	}
	for _, cam := range config.Security.Camera {
		if _, err := cam.TLSOptions().BuildTLSConfig(); err != nil {
			return fmt.Errorf("security.camera %q TLS config error: %w",
				cam.Name, err)
		}
	}

	return nil
}
