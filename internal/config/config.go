package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	AppEnv  string
	Port    string
	BaseURL string
	DryRun  bool

	DBPath    string
	UploadDir string

	AdminAPIKey string

	WhatsAppVerifyToken   string
	WhatsAppAccessToken   string
	WhatsAppPhoneNumberID string
	WhatsAppAPIVersion    string

	LLMEnabled   bool
	OpenAIAPIKey string

	HumanHandoffPhone string
	HumanReviewEmail  string
}

func Load() (Config, error) {
	dryRun, err := envBool("DRY_RUN", true)
	if err != nil {
		return Config{}, err
	}

	llmEnabled, err := envBool("LLM_ENABLED", false)
	if err != nil {
		return Config{}, err
	}

	return Config{
		AppEnv:  envString("APP_ENV", "local"),
		Port:    envString("PORT", "8080"),
		BaseURL: envString("BASE_URL", "http://localhost:8080"),
		DryRun:  dryRun,

		DBPath:    envString("DB_PATH", "./data/app.db"),
		UploadDir: envString("UPLOAD_DIR", "./data/uploads"),

		AdminAPIKey: envString("ADMIN_API_KEY", "change-me"),

		WhatsAppVerifyToken:   envString("WHATSAPP_VERIFY_TOKEN", "change-me"),
		WhatsAppAccessToken:   envString("WHATSAPP_ACCESS_TOKEN", ""),
		WhatsAppPhoneNumberID: envString("WHATSAPP_PHONE_NUMBER_ID", ""),
		WhatsAppAPIVersion:    envString("WHATSAPP_API_VERSION", "v20.0"),

		LLMEnabled:   llmEnabled,
		OpenAIAPIKey: envString("OPENAI_API_KEY", ""),

		HumanHandoffPhone: envString("HUMAN_HANDOFF_PHONE", ""),
		HumanReviewEmail:  envString("HUMAN_REVIEW_EMAIL", ""),
	}, nil
}

func envString(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}

	return fallback
}

func envBool(key string, fallback bool) (bool, error) {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("invalid boolean value for %s", key)
	}

	return parsed, nil
}
