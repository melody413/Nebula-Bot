package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"github.com/joho/godotenv"
	secretmanagerpb "google.golang.org/genproto/googleapis/cloud/secretmanager/v1"
)

func main() {
	godotenv.Load()
	log.SetFlags(log.Lshortfile)

	serverConfig := Config{
		Debug:  !isGAE(),
		DbHost: "localhost",
		DbPort: "8080",
		DbUser: "postgres",
		DbPass: "postgres",
	}

	app, err := CreateApp(serverConfig)
	if err != nil {
		log.Fatalln("failed to create app:", err)
	}

	app.Logger().SetLevel(envOrDefault("LOG_LEVEL", "info"))

	port := ":8080"
	if envPort := os.Getenv("PORT"); envPort != "" {
		port = fmt.Sprintf(":%s", envPort)
	}

	if err = app.Listen(port); err != nil {
		log.Fatalln("server error:", err)
	}
}

func isGAE() bool {
	_, set := os.LookupEnv("GAE_INSTANCE")
	return set
}

func envOrDefault(name, def string) string {
	v, ok := os.LookupEnv(name)
	if !ok {
		return def
	}
	return v
}

type SecretDatabaseInfo struct {
	User     string `json:"user"`
	Pass     string `json:"pass"`
	Name     string `json:"name"`
	Instance string `json:"inst"`
}

func fromSecrets(config *Config) error {
	ctx := context.Background()
	client, err := secretmanager.NewClient(ctx)
	if err != nil {
		return err
	}
	defer client.Close()

	config.RedisAddr = "10.170.137.220:6379"

	dbRequest := &secretmanagerpb.AccessSecretVersionRequest{
		Name: "projects/nebulabots/secrets/api-db/versions/latest",
	}
	result, err := client.AccessSecretVersion(ctx, dbRequest)
	if err != nil {
		return err
	}

	var dbInfo SecretDatabaseInfo
	if err = json.Unmarshal(result.Payload.Data, &dbInfo); err != nil {
		return err
	}
	config.DbUser = dbInfo.User
	config.DbPass = dbInfo.Pass
	config.DbName = dbInfo.Name
	config.DbHost = dbInfo.Instance

	return nil
}
