package config

import (
	"os"
	"strconv"
)

type App struct {
	Name       string
	Env        string
	Host       string
	ImageName  string
	AppVersion string
}

func GetApp() App {
	return App{
		Name:       getEnv("APP_NAME", "Golang"),
		Env:        getEnv("APP_ENV", "local"),
		Host:       getEnv("APP_HOST", "localhost"),
		ImageName:  getEnv("IMAGE_NAME", ""),
		AppVersion: getEnv("APP_VERSION", "v0.0.0"),
	}
}

type Telematic struct {
	ApiUrl   string
	User     string
	Password string
}

func GetTelematic() Telematic {
	return Telematic{
		ApiUrl:   getEnv("TELEMATIC_API_URL", "https://telematics.transtrack.id"),
		User:     getEnv("TELEMATIC_API_USER", "bar"),
		Password: getEnv("TELEMATIC_API_PASSWORD", "password"),
	}
}

type Redis struct {
	Host     string
	Port     string
	Database int
	Password string
	Lifetime string
	Prefix   string
}

func GetRedis() Redis {
	database, _ := strconv.Atoi(getEnv("REDIS_DATABASE", "0"))
	return Redis{
		Host:     getEnv("REDIS_HOST", "127.0.0.1"),
		Port:     getEnv("REDIS_PORT", "6379"),
		Database: database,
		Password: getEnv("REDIS_PASSWORD", ""),
		Lifetime: getEnv("REDIS_LIFETIME", "30s"),
		Prefix:   getEnv("REDIS_PREFIX", "transtrack"),
	}
}

type Database struct {
	Host     string
	Port     string
	Database string
	Username string
	Password string
	Timezone string
}

func GetDatabase() Database {
	return Database{
		Host:     getEnv("DB_HOST", "127.0.0.1"),
		Port:     getEnv("DB_PORT", "5432"),
		Database: getEnv("DB_DATABASE", "golang"),
		Username: getEnv("DB_USERNAME", "root"),
		Password: getEnv("DB_PASSWORD", ""),
		Timezone: getEnv("DB_TIMEZONE", "UTC"),
	}
}

type AWSConfig struct {
	AccessKeyID     string
	SecretAccessKey string
	DefaultRegion   string
	Bucket          string
}

func GetAWS() AWSConfig {
	return AWSConfig{
		AccessKeyID:     getEnv("AWS_ACCESS_KEY_ID", ""),
		SecretAccessKey: getEnv("AWS_SECRET_ACCESS_KEY", ""),
		DefaultRegion:   getEnv("AWS_DEFAULT_REGION", "us-east-1"),
		Bucket:          getEnv("AWS_BUCKET", ""),
	}
}

type Web struct {
	WebUrl string
}

func GetWeb() Web {
	return Web{
		WebUrl: getEnv("WEB_URL", ""),
	}
}

type Encryption struct {
	EncryptionKey         string
	ExternalDecryptionKey string
	JwtSecretKey          []byte
	JwtSecretRefreshKey   []byte
}

func GetEncryption() Encryption {
	return Encryption{
		EncryptionKey:         getEnv("AES_ENCRYPT_KEY", "yy"),
		ExternalDecryptionKey: getEnv("AES_EXTERNAL_DECRYPT_KEY", "yyy"),
		JwtSecretKey:          []byte(getEnv("JWT_SECRET", "xx")),
		JwtSecretRefreshKey:   []byte(getEnv("JWT_SECRET_REFRESH", "xxx")),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
