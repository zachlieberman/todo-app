package internal

import (
	"context"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

var tableName = os.Getenv("DYNAMODB_TABLE_NAME")

func saveTodoItem(ctx context.Context, client *dynamodb.Client, item *TodoItem) error {
	// Implementation for saving the todo item to DynamoDB
	// This function should use the DynamoDB client to put the item into the appropriate table
	// You can use the attribute values from the TodoItem struct to create a PutItemInput and call client.PutItem
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return err
	}
	_, err = client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item:      av,
	})
	if err != nil {
		return err
	}
	return nil
}

func getTodoItemByID(ctx context.Context, client *dynamodb.Client, id string) (*TodoItem, error) {
	// Implementation for retrieving a todo item by ID from DynamoDB
	// This function should use the DynamoDB client to get the item from the appropriate table using the provided ID
	// You can create a GetItemInput with the key and call client.GetItem, then unmarshal the result into a TodoItem struct
	result, err := client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return nil, err
	}
	if result.Item == nil {
		return nil, nil // Item not found
	}

	var item TodoItem
	err = attributevalue.UnmarshalMap(result.Item, &item)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func getAllTodoItems(ctx context.Context, client *dynamodb.Client) ([]TodoItem, error) {
	// Implementation for retrieving all todo items from DynamoDB
	// This function should use the DynamoDB client to scan the appropriate table and return all items as a slice of TodoItem structs
	result, err := client.Scan(ctx, &dynamodb.ScanInput{
		TableName: aws.String(tableName),
	})
	if err != nil {
		return nil, err
	}

	var items []TodoItem
	err = attributevalue.UnmarshalListOfMaps(result.Items, &items)
	if err != nil {
		return nil, err
	}
	return items, nil
}

func deleteTodoItem(ctx context.Context, client *dynamodb.Client, id string) error {
	// Implementation for deleting a todo item by ID from DynamoDB
	// This function should use the DynamoDB client to delete the item from the appropriate table using the provided ID
	_, err := client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
	})
	return err
}
