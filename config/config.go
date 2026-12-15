package config

import "os"

type Config struct{ DB, Redis, Kafka, Bank, Issuer, Realm, Secret string }

func Load() Config {
	return Config{
		DB: os.Getenv("DATABASE_URL"), Redis: "redis:6379", Kafka: "kafka:9094", Bank: "bank:9000",
		Issuer: "https://localhost:8443/realms/Casino", Realm: "http://keycloak:8080/realms/Casino", Secret: os.Getenv("GAME_SECRET"),
	}
}
