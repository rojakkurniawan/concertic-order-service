package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type (
	// Config contains the application's runtime configuration.
	Config struct {
		App      app
		HTTP     http
		Log      log
		PG       pg
		Redis    redis
		RabbitMQ rabbitmq
		Event    event
		Auth     auth
		JWT      jwt
		Metrics  metrics
		Swagger  swagger
	}

	app struct {
		Name    string `env:"APP_NAME,required"`
		Version string `env:"APP_VERSION,required"`
	}

	http struct {
		Port string `env:"HTTP_PORT" envDefault:"8082"`
	}

	log struct {
		Level string `env:"LOG_LEVEL" envDefault:"info"`
	}

	pg struct {
		URL      string `env:"PG_URL,required"`
		PoolMax  int    `env:"PG_POOL_MAX"     envDefault:"5"`
		Timezone string `env:"PG_TIMEZONE"     envDefault:"UTC"`
	}

	redis struct {
		URL     string `env:"REDIS_AUTH_URL,required"`
		PoolMax int    `env:"REDIS_POOL_MAX"          envDefault:"10"`
	}

	rabbitmq struct {
		URL string `env:"RABBITMQ_URL,required"`
	}

	event struct {
		URL string `env:"EVENT_URL" envDefault:"http://localhost:8081"`
	}

	auth struct {
		URL string `env:"AUTH_URL" envDefault:"http://localhost:8080"`
	}

	jwt struct {
		Secret string `env:"JWT_SECRET,required"`
	}

	metrics struct {
		Enabled bool `env:"METRICS_ENABLED" envDefault:"true"`
	}

	swagger struct {
		Enabled bool `env:"SWAGGER_ENABLED" envDefault:"false"`
	}
)

// NewConfig loads the application's configuration from environment variables.
func NewConfig() (*Config, error) {
	cfg := &Config{}

	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config.NewConfig: env.Parse: %w", err)
	}

	return cfg, nil
}
