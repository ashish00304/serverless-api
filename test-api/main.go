package main

import (
	"context"
	"encoding/json"

	"github.com/aws/aws-lambda-go/lambda"
)

// Response struct
type Response struct {
	Message string `json:"message"`
}

// Handler function
func Hello(ctx context.Context) (map[string]interface{}, error) {

	body, _ := json.Marshal(Response{
		Message: "Go Serverless v4! Your function executed successfully!",
	})

	return map[string]interface{}{
		"statusCode": 200,
		"body":       string(body),
	}, nil
}

func main() {
	lambda.Start(Hello)
}