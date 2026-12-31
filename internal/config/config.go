package config

import (
	"log"
	"time"

	"github.com/caarlos0/env/v11"
	r "github.com/redis/go-redis/v9"
)

type Config struct {
	PG    pg
	JWT   jwt
	A2ID  a2id
	App   app
	Cors  cors
	Redis redis
}

type (
	pg struct {
		URL string `env:"PG_URL,required"`
	}

	jwt struct {
		Issuer   string        `env:"JWT_ISSUER"`
		Secret   string        `env:"JWT_SECRET,required,notEmpty"`
		Duration time.Duration `env:"JWT_DURATION" envDefault:"24h"`
	}

	a2id struct {
		Threads uint8  `env:"A2ID_THREADS" envDefault:"1"`
		Iter    uint32 `env:"A2ID_ITER" envDefault:"2"`
		Memory  uint32 `env:"A2ID_MEMORY" envDefault:"65536"`
		KeyLen  uint32 `env:"A2ID_KEY_LEN" envDefault:"32"`
		SaltLen uint32 `env:"A2ID_SALT_LEN" envDefault:"16"`
	}

	app struct {
		Port string `env:"PORT" envDefault:"6789"`
	}

	cors struct {
		AllowedOrigins []string `env:"CORS_ALLOWED_ORIGINS,required,notEmpty"`
		AllowedMethods []string `env:"CORS_ALLOWED_METHODS" envDefault:"GET,POST,PUT,PATCH,DELETE,OPTIONS"`
		AllowedHeaders []string `env:"CORS_ALLOWED_HEADERS" envDefault:"Accept,Authorization,Content-Type"`
	}

	redis struct {
		URL     string `env:"REDIS_URL,required,notEmpty"`
		Options *r.Options
	}
)

func NewConfig() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}

	log.Println(cfg.Redis.URL)
	opts, err := r.ParseURL(cfg.Redis.URL)
	if err != nil {
		return nil, err
	}
	cfg.Redis.Options = opts

	return cfg, nil
}
