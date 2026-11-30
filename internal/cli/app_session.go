package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/jwmoss/goveetl/internal/config"
	"github.com/jwmoss/goveetl/internal/govee"
)

// appClient builds an App client for the configured app base URL. It adds
// the Bearer token to requests within that origin.
func (rc *runtime) appClient(ctx context.Context) (*govee.App, error) {
	cfg := rc.cfg
	if cfg.ClientID == "" {
		cfg.ClientID = uuid.NewString()
		if !rc.g.dryRun {
			if err := config.Save(rc.g.configPath, *cfg); err != nil {
				return nil, err
			}
		}
	}
	headers := govee.AppHeaders{
		AppVersion: govee.DefaultAppVersion,
		ClientID:   cfg.ClientID,
		SysVersion: govee.DefaultSysVersion,
		IotVersion: cfg.IotVersion,
		Language:   "en",
		Country:    "US",
		TimeZone:   localTimeZone(),
		ClientType: govee.ClientTypeIOS,
	}
	_ = ctx
	return govee.NewApp(cfg.BaseURL, cfg.Token, headers.AppVersion, headers, rc.providerOptions()...), nil
}

// localTimeZone returns the IANA zone name the app reports. Go labels the
// host zone "Local", which is not a name Govee recognises.
func localTimeZone() string {
	name := time.Now().Local().Location().String()
	if name == "" || name == "Local" {
		return "UTC"
	}
	return name
}

// openAPIClient builds the official API client with the stored API key.
func (rc *runtime) openAPIClient() (*govee.OpenAPI, error) {
	cfg := rc.cfg
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("please set an API key first: %s_API_KEY, config api_key, or goveetl config set api_key <key>", config.EnvPrefix)
	}
	return govee.NewOpenAPI(cfg.OpenAPIBaseURL, cfg.APIKey, rc.providerOptions()...), nil
}

// saveSession persists login output into config.
func (rc *runtime) saveSession(data *govee.LoginData) error {
	if data.Token == "" {
		return fmt.Errorf("Govee returned an empty app token")
	}
	cfg := rc.cfg
	cfg.Token = data.Token
	if data.RefreshToken != "" {
		cfg.RefreshToken = data.RefreshToken
	}
	if data.Topic != "" {
		cfg.AccountTopic = data.Topic
	}
	if data.AccountID != 0 {
		cfg.AccountID = data.AccountID
	}
	return config.Save(rc.g.configPath, *cfg)
}

func (rc *runtime) requireToken() error {
	if rc.cfg.Token == "" {
		return fmt.Errorf("app session missing: run goveetl auth login --email <email>, or set GOVEETL_TOKEN")
	}
	return nil
}
