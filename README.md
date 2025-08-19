# Chirpy

Chirpy is a simple, lightweight backend server for a social media application, written in Go. It provides a RESTful API for creating, reading, and managing users and "chirps" (short text-based messages).

## Features

*   **User Management**: Create, retrieve, and update user information.
*   **Chirp Management**: Create, retrieve, and delete chirps.
*   **Authentication**: Secure API endpoints using JSON Web Tokens (JWT).
*   **Database Interaction**: Persists data in a SQL database.
*   **Health Check**: An endpoint to monitor the server's status.

## Tech Stack

*   **Language**: Go
*   **Database**: SQL
*   **Database Tooling**: `sqlc` for generating type-safe Go code from SQL queries.

## Getting Started

### Prerequisites

*   Go
*   A running SQL database (e.g., PostgreSQL, SQLite)
*   `sqlc`

### Installation

1.  Clone the repository:
    ```sh
    git clone https://github.com/your-username/chirpy.git
    cd chirpy
    ```
2.  Install dependencies:
    ```sh
    go mod tidy
    ```
3.  Configure your database connection details in the application.
4.  Run the `sqlc` command to generate the database access code:
    ```sh
    sqlc generate
    ```
5.  Run the server:
    ```sh
    go run main.go
    ```

## API Endpoints

The server exposes a set of RESTful API endpoints for interacting with the application. Refer to the source code for details on the available endpoints.
