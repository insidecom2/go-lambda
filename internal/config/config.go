package config

type Database struct {
	DB_TYPE     string
	DB_URL      string
	DB_PORT     string
	DB_USER     string
	DB_PASSWORD string
	DB_NAME     string
}

type Config struct {
	AWS_LAMBDA_RUNTIME_API string
	DB                     Database
}
