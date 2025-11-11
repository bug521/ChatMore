package util

import (
	"errors"
	"net/url"
)

func ValidateEmail(email string) error {
	if email == "" {
		return errors.New("email is required")
	}
	return nil
}

func ValidatePassword(password string) error {
	if len(password) < 6 {
		return errors.New("password must be at least 6 characters")
	}
	return nil
}

func ValidateURL(urlStr string) error {
	if urlStr == "" {
		return errors.New("URL is required")
	}
	_, err := url.Parse(urlStr)
	if err != nil {
		return errors.New("invalid URL format")
	}
	return nil
}

func ValidateAPIKey(apiKey string) error {
	if apiKey == "" {
		return errors.New("API key is required")
	}
	return nil
}
