# Go User CRUD App

A RESTful user-management API built with Go, Gin, PostgreSQL, and pgx. It provides health-check and basic CRUD operations for users.

## Features

- Health-check endpoint
- Create, read, update, and delete users
- PostgreSQL connection pooling
- Environment-based configuration
- Layered repository, service, handler, route, model, and database structure

## Tech Stack

- Go
- Gin web framework
- PostgreSQL
- pgx connection pool
- godotenv

## Project Structure

```text
.
|-- config/           # Environment configuration
|-- database/         # PostgreSQL connection setup
|-- handlers/         # HTTP request handlers
|-- models/           # Request and response types
|-- repositories/     # Database queries
|-- routes/           # Gin route definitions
|-- services/         # Business logic
|-- main.go           # Application entry point
|-- go.mod            # Go module dependencies
`-- .env              # Local environment variables
```

## Prerequisites

- Go 1.27 or later
- PostgreSQL 12 or later
- PostgreSQL database and user credentials

Check your Go installation:

```powershell
go version
```

## Database Setup

Create a PostgreSQL database and a `users` table:

```sql
CREATE DATABASE with_go;

\c with_go

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

## Configuration

The application loads configuration from a `.env` file in the project root or from system environment variables.

```env
APP_PORT=8080
DATABASE_URL=postgresql://postgres:your_password@localhost:5432/with_go?sslmode=disable
```

| Variable | Required | Description | Default |
| --- | --- | --- | --- |
| `APP_PORT` | No | Port used by the HTTP server | `8080` |
| `DATABASE_URL` | Yes | PostgreSQL connection string | None |

Replace `your_password` with the password for your PostgreSQL user.

## Installation

Clone or download the repository, open PowerShell in the project directory, and download dependencies:

```powershell
git clone <repository-url>
cd user-crud-app
go mod download
```

## Running the Application

Start the server:

```powershell
go run main.go
```

Alternatively, build and run the executable:

```powershell
go build -o user-crud-app.exe main.go
.\user-crud-app.exe
```

The application will be available at `http://localhost:8080` unless `APP_PORT` is changed.

## API Endpoints

| Method | Endpoint | Description |
| --- | --- | --- |
| `GET` | `/` | Redirects to `/health` |
| `GET` | `/health` | Reports server health and uptime |
| `GET` | `/user/` | Returns all users |
| `GET` | `/user/:id` | Returns a user by ID |
| `POST` | `/user/` | Creates a user |
| `PATCH` | `/user/:id` | Updates a user |
| `DELETE` | `/user/:id` | Deletes a user |

The trailing slash is significant for the user routes.

## Example Requests

Check server health:

```powershell
curl.exe http://localhost:8080/health
```

Create a user:

```powershell
curl.exe -X POST http://localhost:8080/user/ `
  -H "Content-Type: application/json" `
  -d '{\"name\":\"Rajat Sharma\",\"email\":\"rajat@example.com\",\"password\":\"secret123\"}'
```

Get all users:

```powershell
curl.exe http://localhost:8080/user/
```

Get one user:

```powershell
curl.exe http://localhost:8080/user/1
```

Update a user:

```powershell
curl.exe -X PATCH http://localhost:8080/user/1 `
  -H "Content-Type: application/json" `
  -d '{\"name\":\"Rajat Kumar\",\"email\":\"rajat.kumar@example.com\",\"password\":\"new-password\"}'
```

Delete a user:

```powershell
curl.exe -X DELETE http://localhost:8080/user/1
```

## Request Body

Create and update operations accept JSON in this format:

```json
{
  "name": "Rajat Sharma",
  "email": "rajat@example.com",
  "password": "secret123"
}
```

## Development

Run Go formatting:

```powershell
gofmt -w .\main.go .\config .\database .\handlers .\models .\repositories .\routes .\services
```

Run the test/build checks:

```powershell
go test ./...
go vet ./...
go build ./...
```

## Security Notes

- The current implementation stores passwords directly in the database. Use a password hashing library such as `bcrypt` before deploying an application that handles real credentials.
- Do not commit a real `.env` file or database credentials to source control.
- Add authentication and authorization for protected deployments.
