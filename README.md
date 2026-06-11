# Todo App

A serverless todo API built with Go, AWS Lambda, API Gateway, and DynamoDB. Includes a self-contained HTML frontend that runs locally and signs requests with AWS Signature V4.

## Architecture

- **Runtime**: Go on AWS Lambda (`provided.al2023`)
- **API**: AWS API Gateway (REST) with `AWS_IAM` auth on all data endpoints
- **Database**: DynamoDB (on-demand billing)
- **IaC**: AWS SAM
- **Frontend**: Single `index.html` — no build step, no dependencies

## API

| Method | Path | Description |
|--------|------|-------------|
| GET | `/todos` | List all todos |
| POST | `/todos` | Create a todo |
| GET | `/todos/{id}` | Get a todo by ID |
| PUT | `/todos/{id}` | Replace a todo |
| PATCH | `/todos/{id}` | Toggle completed |
| DELETE | `/todos/{id}` | Delete a todo |

All endpoints require AWS IAM authentication (SigV4 signed requests).

### Todo schema

```json
{
  "id": "uuid",
  "title": "string",
  "description": "string",
  "completed": false,
  "created_at": "2024-01-01T00:00:00Z",
  "due_date": "2024-01-15T00:00:00Z"
}
```

## Deploy

**Prerequisites**: AWS CLI, SAM CLI, Go 1.21+

```bash
make build
sam deploy --guided
```

`sam deploy --guided` will prompt for stack name, region, and table name, then save a `samconfig.toml` for future deploys.

## Frontend

Open `index.html` directly in a browser. Enter your AWS credentials (Access Key ID, Secret Access Key, region) and the API Gateway URL from the SAM deploy output, then click **Connect & load todos**.

Credentials are used only in-memory to sign requests — they are never sent to any server other than AWS.

> The frontend uses the Web Crypto API for SigV4 signing, so it requires a modern browser and either `localhost` or HTTPS (no `file://`). Serve it locally with `python3 -m http.server` or any static file server.

## Project structure

```
.
├── main.go               # Lambda entrypoint
├── internal/
│   ├── handler.go        # HTTP routing + CORS
│   ├── todo.go           # Request handlers
│   └── dynamodb.go       # DynamoDB operations
├── template.yaml         # SAM / CloudFormation template
├── Makefile              # Build targets
└── index.html            # Local browser frontend
```
