package config

import (
	"os"
	"testing"
)

var configEnvKeys = []string{
	"APP_ENV",
	"PORT",
	"BASE_URL",
	"DRY_RUN",
	"DB_PATH",
	"UPLOAD_DIR",
	"ADMIN_API_KEY",
	"WHATSAPP_VERIFY_TOKEN",
	"WHATSAPP_ACCESS_TOKEN",
	"WHATSAPP_PHONE_NUMBER_ID",
	"WHATSAPP_API_VERSION",
	"LLM_ENABLED",
	"OPENAI_API_KEY",
	"HUMAN_HANDOFF_PHONE",
	"HUMAN_REVIEW_EMAIL",
}

func TestLoadDefaults(t *testing.T) {
	clearConfigEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.AppEnv != "local" {
		t.Fatalf("AppEnv = %q, want local", cfg.AppEnv)
	}
	if cfg.Port != "8080" {
		t.Fatalf("Port = %q, want 8080", cfg.Port)
	}
	if cfg.BaseURL != "http://localhost:8080" {
		t.Fatalf("BaseURL = %q, want http://localhost:8080", cfg.BaseURL)
	}
	if cfg.DryRun != true {
		t.Fatalf("DryRun = %v, want true", cfg.DryRun)
	}
	if cfg.DBPath != "./data/app.db" {
		t.Fatalf("DBPath = %q, want ./data/app.db", cfg.DBPath)
	}
	if cfg.UploadDir != "./data/uploads" {
		t.Fatalf("UploadDir = %q, want ./data/uploads", cfg.UploadDir)
	}
	if cfg.AdminAPIKey != "change-me" {
		t.Fatalf("AdminAPIKey = %q, want change-me", cfg.AdminAPIKey)
	}
	if cfg.WhatsAppVerifyToken != "change-me" {
		t.Fatalf("WhatsAppVerifyToken = %q, want change-me", cfg.WhatsAppVerifyToken)
	}
	if cfg.WhatsAppAccessToken != "" {
		t.Fatalf("WhatsAppAccessToken = %q, want empty", cfg.WhatsAppAccessToken)
	}
	if cfg.WhatsAppPhoneNumberID != "" {
		t.Fatalf("WhatsAppPhoneNumberID = %q, want empty", cfg.WhatsAppPhoneNumberID)
	}
	if cfg.WhatsAppAPIVersion != "v20.0" {
		t.Fatalf("WhatsAppAPIVersion = %q, want v20.0", cfg.WhatsAppAPIVersion)
	}
	if cfg.LLMEnabled != false {
		t.Fatalf("LLMEnabled = %v, want false", cfg.LLMEnabled)
	}
	if cfg.OpenAIAPIKey != "" {
		t.Fatalf("OpenAIAPIKey = %q, want empty", cfg.OpenAIAPIKey)
	}
	if cfg.HumanHandoffPhone != "" {
		t.Fatalf("HumanHandoffPhone = %q, want empty", cfg.HumanHandoffPhone)
	}
	if cfg.HumanReviewEmail != "" {
		t.Fatalf("HumanReviewEmail = %q, want empty", cfg.HumanReviewEmail)
	}
}

func TestLoadEnvOverrides(t *testing.T) {
	clearConfigEnv(t)

	t.Setenv("APP_ENV", "test")
	t.Setenv("PORT", "9090")
	t.Setenv("BASE_URL", "http://example.test")
	t.Setenv("DRY_RUN", "false")
	t.Setenv("DB_PATH", "/tmp/test.db")
	t.Setenv("UPLOAD_DIR", "/tmp/uploads")
	t.Setenv("ADMIN_API_KEY", "admin-test")
	t.Setenv("WHATSAPP_VERIFY_TOKEN", "verify-test")
	t.Setenv("WHATSAPP_ACCESS_TOKEN", "whatsapp-token")
	t.Setenv("WHATSAPP_PHONE_NUMBER_ID", "phone-number-id")
	t.Setenv("WHATSAPP_API_VERSION", "v21.0")
	t.Setenv("LLM_ENABLED", "true")
	t.Setenv("OPENAI_API_KEY", "openai-test")
	t.Setenv("HUMAN_HANDOFF_PHONE", "+593991234567")
	t.Setenv("HUMAN_REVIEW_EMAIL", "review@example.test")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.AppEnv != "test" {
		t.Fatalf("AppEnv = %q, want test", cfg.AppEnv)
	}
	if cfg.Port != "9090" {
		t.Fatalf("Port = %q, want 9090", cfg.Port)
	}
	if cfg.BaseURL != "http://example.test" {
		t.Fatalf("BaseURL = %q, want http://example.test", cfg.BaseURL)
	}
	if cfg.DryRun != false {
		t.Fatalf("DryRun = %v, want false", cfg.DryRun)
	}
	if cfg.DBPath != "/tmp/test.db" {
		t.Fatalf("DBPath = %q, want /tmp/test.db", cfg.DBPath)
	}
	if cfg.UploadDir != "/tmp/uploads" {
		t.Fatalf("UploadDir = %q, want /tmp/uploads", cfg.UploadDir)
	}
	if cfg.AdminAPIKey != "admin-test" {
		t.Fatalf("AdminAPIKey = %q, want admin-test", cfg.AdminAPIKey)
	}
	if cfg.WhatsAppVerifyToken != "verify-test" {
		t.Fatalf("WhatsAppVerifyToken = %q, want verify-test", cfg.WhatsAppVerifyToken)
	}
	if cfg.WhatsAppAccessToken != "whatsapp-token" {
		t.Fatalf("WhatsAppAccessToken = %q, want whatsapp-token", cfg.WhatsAppAccessToken)
	}
	if cfg.WhatsAppPhoneNumberID != "phone-number-id" {
		t.Fatalf("WhatsAppPhoneNumberID = %q, want phone-number-id", cfg.WhatsAppPhoneNumberID)
	}
	if cfg.WhatsAppAPIVersion != "v21.0" {
		t.Fatalf("WhatsAppAPIVersion = %q, want v21.0", cfg.WhatsAppAPIVersion)
	}
	if cfg.LLMEnabled != true {
		t.Fatalf("LLMEnabled = %v, want true", cfg.LLMEnabled)
	}
	if cfg.OpenAIAPIKey != "openai-test" {
		t.Fatalf("OpenAIAPIKey = %q, want openai-test", cfg.OpenAIAPIKey)
	}
	if cfg.HumanHandoffPhone != "+593991234567" {
		t.Fatalf("HumanHandoffPhone = %q, want +593991234567", cfg.HumanHandoffPhone)
	}
	if cfg.HumanReviewEmail != "review@example.test" {
		t.Fatalf("HumanReviewEmail = %q, want review@example.test", cfg.HumanReviewEmail)
	}
}

func TestLoadInvalidBool(t *testing.T) {
	clearConfigEnv(t)

	t.Setenv("DRY_RUN", "sometimes")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}
}

func clearConfigEnv(t *testing.T) {
	t.Helper()

	original := make(map[string]*string, len(configEnvKeys))
	for _, key := range configEnvKeys {
		value, ok := os.LookupEnv(key)
		if ok {
			valueCopy := value
			original[key] = &valueCopy
		} else {
			original[key] = nil
		}

		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
	}

	t.Cleanup(func() {
		for _, key := range configEnvKeys {
			value := original[key]
			if value == nil {
				_ = os.Unsetenv(key)
				continue
			}

			_ = os.Setenv(key, *value)
		}
	})
}
