package internal

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

var corsHeaders = map[string]string{
	"Access-Control-Allow-Origin":  "*",
	"Access-Control-Allow-Headers": "Content-Type,X-Amz-Date,Authorization,X-Api-Key,X-Amz-Security-Token",
	"Access-Control-Allow-Methods": "GET,POST,PUT,DELETE,PATCH,OPTIONS",
}

func withCORS(r events.APIGatewayProxyResponse) events.APIGatewayProxyResponse {
	if r.Headers == nil {
		r.Headers = make(map[string]string)
	}
	for k, v := range corsHeaders {
		r.Headers[k] = v
	}
	if r.Headers["Content-Type"] == "" {
		r.Headers["Content-Type"] = "application/json"
	}
	return r
}

func Handler(client *dynamodb.Client) func(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return func(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		if request.HTTPMethod == "OPTIONS" {
			return withCORS(events.APIGatewayProxyResponse{StatusCode: 200}), nil
		}

		var res events.APIGatewayProxyResponse
		var err error

		switch request.HTTPMethod {
		case "GET":
			if _, exists := request.PathParameters["id"]; exists {
				res, err = GetTodoByID(ctx, request, client)
			} else {
				res, err = GetAllTodos(ctx, request, client)
			}
		case "POST":
			res, err = CreateTodo(ctx, request, client)
		case "PUT":
			res, err = UpdateTodo(ctx, request, client)
		case "DELETE":
			res, err = DeleteTodo(ctx, request, client)
		case "PATCH":
			res, err = PatchTodo(ctx, request, client)
		default:
			res = events.APIGatewayProxyResponse{StatusCode: 405, Body: "Method Not Allowed"}
		}

		return withCORS(res), err
	}
}
