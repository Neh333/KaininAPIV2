package config

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/neh333/KaininAPIV2/internal/libs/utils"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

type EnvType string

const DEV_ENV EnvType = "DEV"
const PROD_ENV EnvType = "PROD"

// CONFIG contains all the values in .env.
var CONFIG ConfigSchema = ConfigSchema{}

const DefaultEnvFilename = ".env"

// ConfigSchema should have the same structure as .env.
type ConfigSchema struct {
	Env     EnvType
	Port    string
	Version string

	AllowedOrigins []string

	DevBaseURL  string
	ProdBaseURL string

	SupertokensConnectionURI string
	SupertokensAPIKey        string
	SupertokensAppName       string
	SupertokensAPIDomain     string
	SupertokensWebsiteDomain string
	SupertokensAPIBasePath   string
	SupertokensWebBasePath   string

	// JWT
	JwtSecret             string
	JwtRefreshTokenSecret string
	TokenExpiration       string

	// Mailgun
	MailgunDomain string
	MailgunApiKey string

	// Emails
	EmailHello string

	// Stripe
	StripeKey            string
	StripeEndpointSecret string
	// Square
	SquareToken string
	// SquarePaymentsSandbox takes test payments while the catalog stays live.
	SquarePaymentsSandbox        bool
	SquareWebhookSignatureKey    string
	SquareWebhookNotificationURL string
	// Brevo
	BrevoAPIKey string

	// Sentry
	SentryDsn string

	// GCP
	GcpCredentialsToken string
}

func LoadConfig() (ConfigSchema, error) {
	env := flag.String("envfilename", DefaultEnvFilename, "environment")
	flag.Parse()

	err := godotenv.Load(*env)
	if err != nil {
		logrus.WithError(err).Error("Can't load config from .env. Problem with .env, or the server is in production environment.")
	}
	envType := EnvType(strings.ToUpper(os.Getenv("ENV")))
	squareTokenName, webhookPrefix := "SQUARE_TOKEN", "TEST_"
	switch envType {
	case DEV_ENV:
	case PROD_ENV:
		squareTokenName, webhookPrefix = "PROD_SQUARE_TOKEN", "PROD_"
	default:
		return ConfigSchema{}, fmt.Errorf("ENV must be %q or %q, got %q", DEV_ENV, PROD_ENV, envType)
	}

	paymentsEnv := strings.ToLower(os.Getenv("SQUARE_PAYMENTS_ENV"))
	if paymentsEnv != "" && paymentsEnv != "sandbox" && paymentsEnv != "production" {
		return ConfigSchema{}, fmt.Errorf("SQUARE_PAYMENTS_ENV must be sandbox or production, got %q", paymentsEnv)
	}

	config := ConfigSchema{
		Env:  envType,
		Port: os.Getenv("PORT"),
		// Not VERSION: the Square SDK sends that as its Square-Version header.
		Version:                  os.Getenv("API_VERSION"),
		DevBaseURL:               os.Getenv("DEV_BASE_URL"),
		ProdBaseURL:              os.Getenv("PROD_BASE_URL"),
		SupertokensConnectionURI: os.Getenv("SUPERTOKENS_CONNECTION_URI"),
		SupertokensAPIKey:        os.Getenv("SUPERTOKENS_API_KEY"),
		SupertokensAppName:       os.Getenv("SUPERTOKENS_APP_NAME"),
		SupertokensAPIDomain:     os.Getenv("SUPERTOKENS_API_DOMAIN"),
		SupertokensWebsiteDomain: os.Getenv("SUPERTOKENS_WEBSITE_DOMAIN"),
		SupertokensAPIBasePath:   os.Getenv("SUPERTOKENS_API_BASE_PATH"),
		SupertokensWebBasePath:   os.Getenv("SUPERTOKENS_WEBSITE_BASE_PATH"),

		AllowedOrigins: utils.ParseCsvLine(os.Getenv("ALLOWED_ORIGINS")),

		JwtSecret:             os.Getenv("JWT_SECRET"),
		JwtRefreshTokenSecret: os.Getenv("JWT_REFRESH_TOKEN_SECRET"),
		TokenExpiration:       os.Getenv("TOKEN_EXPIRATION"),

		SquareToken:                  os.Getenv(squareTokenName),
		SquarePaymentsSandbox:        envType == DEV_ENV || paymentsEnv == "sandbox",
		SquareWebhookSignatureKey:    os.Getenv(webhookPrefix + "SQUARE_WEBHOOK_SIGNATURE_KEY"),
		SquareWebhookNotificationURL: os.Getenv(webhookPrefix + "SQUARE_WEBHOOK_NOTIFICATION_URL"),
		BrevoAPIKey:                  os.Getenv("BREVO_API_KEY"),

		SentryDsn: os.Getenv("SENTRY_DSN"),

		GcpCredentialsToken: os.Getenv("GCP_CREDENTIALS_TOKEN"),
	}

	// All config variables in the app can be accessed by config.CONFIG anywhere in the app.
	CONFIG = config

	return config, nil
}
