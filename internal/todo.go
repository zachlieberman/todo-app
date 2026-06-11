package internal

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

type TodoItem struct {
	ID          string     `json:"id" dynamodbav:"id"`
	Title       string     `json:"title" dynamodbav:"title"`
	Description string     `json:"description" dynamodbav:"description"`
	Completed   bool       `json:"completed" dynamodbav:"completed"`
	CreatedAt   time.Time  `json:"created_at" dynamodbav:"created_at"`
	DueDate     *time.Time `json:"due_date,omitempty" dynamodbav:"due_date,omitempty"`
}

func CreateTodo(ctx context.Context, request events.APIGatewayProxyRequest, client *dynamodb.Client) (events.APIGatewayProxyResponse, error) {
	// Implementation for creating a new todo item
	bodyBytes := request.Body
	item := new(TodoItem)
	err := json.Unmarshal([]byte(bodyBytes), item)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 400,
			Body:       "Invalid request body",
		}, nil
	}
	if item.Title == "" {
		return events.APIGatewayProxyResponse{
			StatusCode: 400,
			Body:       "Title is required",
		}, nil
	}

	item.ID = uuid.New().String()
	item.CreatedAt = time.Now()

	// Code to save the item to DynamoDB goes here
	err = saveTodoItem(ctx, client, item)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       "Failed to create todo item",
		}, nil
	}

	body, err := json.Marshal(item)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       "Failed to marshal todo item",
		}, nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: 201,
		Body:       string(body),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}

func GetTodoByID(ctx context.Context, request events.APIGatewayProxyRequest, client *dynamodb.Client) (events.APIGatewayProxyResponse, error) {
	// Implementation for retrieving a todo item by ID
	id := request.PathParameters["id"]

	item, err := getTodoItemByID(ctx, client, id)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       "Failed to retrieve todo item",
		}, nil
	}
	if item == nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 404,
			Body:       "Todo item not found",
		}, nil
	}

	body, err := json.Marshal(item)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       "Failed to marshal todo item",
		}, nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Body:       string(body),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}

func GetAllTodos(ctx context.Context, request events.APIGatewayProxyRequest, client *dynamodb.Client) (events.APIGatewayProxyResponse, error) {
	// Implementation for retrieving all todo items
	// This function should use the DynamoDB client to scan the appropriate table and return all items as a JSON array

	allTodos, err := getAllTodoItems(ctx, client)

	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       "Failed to retrieve todo items",
		}, nil
	}

	body, err := json.Marshal(allTodos)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       "Failed to marshal todo items",
		}, nil
	}
	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Body:       string(body),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}

func UpdateTodo(ctx context.Context, request events.APIGatewayProxyRequest, client *dynamodb.Client) (events.APIGatewayProxyResponse, error) {
	// Implementation for updating an existing todo item
	// This function should parse the request body for the updated fields, retrieve the existing item from DynamoDB, update the fields, and save it back to DynamoDB
	bodyBytes := request.Body
	id := request.PathParameters["id"]

	existingItem, err := getTodoItemByID(ctx, client, id)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       "Failed to retrieve existing todo item",
		}, nil
	}
	if existingItem == nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 404,
			Body:       "Todo item not found",
		}, nil
	}

	var updatedFields map[string]interface{}
	err = json.Unmarshal([]byte(bodyBytes), &updatedFields)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 400,
			Body:       "Invalid request body",
		}, nil
	}

	if title, ok := updatedFields["title"].(string); ok {
		existingItem.Title = title
	}
	if description, ok := updatedFields["description"].(string); ok {
		existingItem.Description = description
	}
	if completed, ok := updatedFields["completed"].(bool); ok {
		existingItem.Completed = completed
	}
	if dueDateStr, ok := updatedFields["due_date"].(string); ok {
		dueDate, err := time.Parse(time.RFC3339, dueDateStr)
		if err != nil {
			return events.APIGatewayProxyResponse{
				StatusCode: 400,
				Body:       "Invalid due_date format, expected RFC3339",
			}, nil
		}
		existingItem.DueDate = &dueDate
	}

	err = saveTodoItem(ctx, client, existingItem)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       "Failed to update todo item",
		}, nil
	}

	body, err := json.Marshal(existingItem)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       "Failed to marshal updated todo item",
		}, nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Body:       string(body),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}

func DeleteTodo(ctx context.Context, request events.APIGatewayProxyRequest, client *dynamodb.Client) (events.APIGatewayProxyResponse, error) {
	// Implementation for deleting a todo item by ID
	// This function should use the DynamoDB client to delete the item from the appropriate table using the provided ID
	id := request.PathParameters["id"]

	err := deleteTodoItem(ctx, client, id)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       "Failed to delete todo item",
		}, nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: 204,
	}, nil
}

func PatchTodo(ctx context.Context, request events.APIGatewayProxyRequest, client *dynamodb.Client) (events.APIGatewayProxyResponse, error) {
	// Implementation for partially updating a todo item by ID
	// This function should parse the request body for the fields to update, retrieve the existing item from DynamoDB, update the specified fields, and save it back to DynamoDB
	id := request.PathParameters["id"]
	item, err := getTodoItemByID(ctx, client, id)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       "Failed to retrieve todo item",
		}, nil
	}
	if item == nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 404,
			Body:       "Todo item not found",
		}, nil
	}
	item.Completed = !item.Completed

	err = saveTodoItem(ctx, client, item)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       "Failed to update todo item",
		}, nil
	}

	body, err := json.Marshal(item)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       "Failed to marshal updated todo item",
		}, nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Body:       string(body),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}
