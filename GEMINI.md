# Project Overview

This is a Go web application that serves as a simple API. It is containerized using Docker and includes a basic setup for routing, controllers, and services. The application exposes a `/hello` endpoint and has a partially implemented user authentication feature.

## Main Technologies

*   **Go:** The primary programming language for the application.
*   **Docker:** Used for containerization and deployment.

## Architecture

The project follows a clean architecture pattern, with the code organized into the following layers:

*   **`cmd`:** Contains the main application entry point.
*   **`internal`:**
    *   **`controller`:** Handles incoming HTTP requests.
    *   **`service`:** Contains the business logic.
    *   **`caseUse`:** Implements specific use cases.
    *   **`domain/entities`:** Defines the core domain models.
    *   **`infra/routers`:** Manages application routing.
*   **`pkg`:** Intended for reusable code.

# Building and Running

To build and run the application, use the following command:

```bash
docker compose up --build
```

The application will be available at `http://localhost:8080`.

## Endpoints

*   **`GET /hello`:** Returns a "Hello World" JSON response.

# Development Conventions

*   **Clean Architecture:** The code is structured to separate concerns, with distinct layers for controllers, services, use cases, and domain entities.
*   **HMAC Authentication:** The `auth.go` file suggests the use of HMAC for password verification.
*   **Dockerized Development:** The project is set up for a container-based development workflow.

# Committing

*   **Semantic Commits:** All commits should follow the semantic commit convention.

# Git Flow

*   **Finishing a feature:** See the [Git Flow Configuration](docs/CONFIG.md) for instructions on how to finish a feature branch.