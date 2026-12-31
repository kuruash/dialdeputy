// Package config loads gateway settings from the process environment.
package config

import (
	"errors"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type Config struct {
	Port              int
	TwilioAccountSID  string
	TwilioAuthToken   string
	TwilioPhoneNumber string
	PublicBaseURL     string
}

// Load accepts an unconfigured voice gateway, but rejects partial voice settings.
func Load() (Config, error) {
	port, err := portFromEnv()
	if err != nil {
		return Config{}, err
	}
	cfg := Config{
		Port:              port,
		TwilioAccountSID:  os.Getenv("TWILIO_ACCOUNT_SID"),
		TwilioAuthToken:   os.Getenv("TWILIO_AUTH_TOKEN"),
		TwilioPhoneNumber: os.Getenv("TWILIO_PHONE_NUMBER"),
		PublicBaseURL:     os.Getenv("PUBLIC_BASE_URL"),
	}
	if cfg.TwilioAccountSID != "" || cfg.TwilioAuthToken != "" || cfg.TwilioPhoneNumber != "" || cfg.PublicBaseURL != "" {
		if err := cfg.ValidateVoice(); err != nil {
			return Config{}, err
		}
	}
	return cfg, nil
}

func portFromEnv() (int, error) {
	value, set := os.LookupEnv("PORT")
	if !set {
		return 8080, nil
	}
	port, err := strconv.ParseUint(value, 10, 16)
	if err != nil || port == 0 {
		return 0, errors.New("PORT must be a decimal integer from 1 to 65535")
	}
	return int(port), nil
}

var (
	accountSID = regexp.MustCompile("^AC[0-9a-fA-F]{32}$")
	e164       = regexp.MustCompile(`^\+[1-9][0-9]{1,14}$`)
)

// ValidateVoice requires all settings needed for voice, even if none were supplied.
func (c Config) ValidateVoice() error {
	if !accountSID.MatchString(c.TwilioAccountSID) {
		return errors.New("TWILIO_ACCOUNT_SID is required and must be AC followed by 32 hexadecimal digits")
	}
	if strings.TrimSpace(c.TwilioAuthToken) == "" {
		return errors.New("TWILIO_AUTH_TOKEN is required")
	}
	if !e164.MatchString(c.TwilioPhoneNumber) {
		return errors.New("TWILIO_PHONE_NUMBER is required and must use E.164 format")
	}
	u, err := url.Parse(c.PublicBaseURL)
	// Parse errors can contain the input, so return only a fixed message.
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return errors.New("PUBLIC_BASE_URL is required and must be an HTTPS URL with a host and no embedded credentials")
	}
	return nil
}
