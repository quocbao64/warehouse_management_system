# API Documentation

## Overview

WMS API uses **OpenAPI 3.0** specification for API documentation.

## Available Documentation

| URL                  | Description                           |
| -------------------- | ------------------------------------- |
| `/docs`              | Swagger UI - Interactive API explorer |
| `/redoc`             | ReDoc - Clean API documentation       |
| `/docs/swagger.yaml` | Raw OpenAPI spec file                 |

## Files Structure

```
docs/
├── api/
│   └── README.md          # This file
├── swagger.yaml           # Main OpenAPI specification
└── postman/
    └── WMS.postman_collection.json  # Postman collection
```

## Swagger UI

Access: http://localhost:8080/docs

![Swagger UI](https://swagger.io/swagger/media/assets/images/swagger_logo.svg)

Features:

-   Try out API endpoints directly
-   View request/response schemas
-   Download OpenAPI spec

## ReDoc

Access: http://localhost:8080/redoc

Features:

-   Clean, responsive documentation
-   Better for reading/sharing
-   Code samples in multiple languages

## Updating API Spec

1. Edit `docs/swagger.yaml`
2. Restart the server
3. Changes reflect immediately at `/docs`

## Generating Client SDKs

Using OpenAPI Generator:

```bash
# Install
npm install @openapitools/openapi-generator-cli -g

# Generate TypeScript client
openapi-generator-cli generate \
  -i docs/swagger.yaml \
  -g typescript-axios \
  -o ./sdk/typescript

# Generate Go client
openapi-generator-cli generate \
  -i docs/swagger.yaml \
  -g go \
  -o ./sdk/go
```

## Validation

Validate spec using:

```bash
# Using swagger-cli
npx swagger-cli validate docs/swagger.yaml

# Using spectral
npx spectral lint docs/swagger.yaml
```
