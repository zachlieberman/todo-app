package main

import (
	"context"
	"log"
	"os"

	"todo-app/internal"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func main() {
	region := os.Getenv("AWS_REGION")

	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(region))
	if err != nil {
		log.Fatalf("unable to load AWS SDK config, %v", err)
	}

	client := dynamodb.NewFromConfig(cfg)

	lambda.Start(internal.Handler(client))
}
