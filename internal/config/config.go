package config

import "github.com/ilyakaznacheev/cleanenv"

type Setting struct {
	Server struct {
		Port int `yaml:"port" env:"SERVER_PORT" env-default:"8080"`
	} `yaml:"server"`

	Database struct {
		URL string `yaml:"url" env:"DATABASE_URL"`
	} `yaml:"database"`

	AppEnv string `yaml:"app_env" env:"APP_ENV" env-default:"development"`
}

func LoadConfig(path string) (*Setting, error) {

	var setting Setting

	if err := cleanenv.ReadConfig(path, &setting); err != nil {
		return nil, err
	}

	if err := cleanenv.ReadEnv(&setting); err != nil {
		return nil, err
	}

	return &setting, nil

}
