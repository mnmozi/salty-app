# Salty App

A Go web application that uses OpenAI to generate Terragrunt/Terraform infrastructure configurations from natural language prompts.

## Overview

Salty App is an AI-powered DevOps assistant that helps generate AWS infrastructure configurations. Users provide natural language descriptions of their infrastructure needs, and the app uses OpenAI's API with JSON Schema constraints to generate valid Terragrunt input files.

### Supported Infrastructure Components

- **Load Balancers (ALB)** - Internal/external, listeners, SSL certificates
- **Security Groups** - Ingress/egress rules, CIDR blocks, security group references
- **Private DNS Records** - Route53 alias records, TTL configuration
- **CloudFront VPC Endpoints** - Origin protocol policies, SSL configuration

## Tech Stack

- **Go 1.21+** - Backend language
- **Chi Router** - HTTP routing
- **OpenAI API** - AI-powered configuration generation
- **AWS SDK** - S3 integration for template storage
- **CSRF Protection** - Gorilla CSRF middleware

## Getting Started

### Prerequisites

- Go 1.21 or higher
- OpenAI API key
- AWS credentials (for S3 template storage)

### Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/mnmozi/salty-app.git
   cd salty-app
   ```

2. Copy the example environment file and configure it:
   ```bash
   cp .env.example .env
   ```

3. Edit `.env` with your credentials:
   ```
   TEMPLATES_S3_BUCKET=your-s3-bucket-name
   TEMPLATES_S3_PREFIX=your-s3-prefix
   OPENAI_API_KEY=your-openai-api-key
   OPENAI_MODEL=gpt-4.5-preview
   ```

4. Install dependencies:
   ```bash
   go mod download
   ```

5. Run the application:
   ```bash
   go run main.go
   ```

The server will start on `http://localhost:3000`.

## API Endpoints

| Method | Endpoint      | Description                                      |
|--------|---------------|--------------------------------------------------|
| GET    | `/`           | Home page                                        |
| GET    | `/tg`         | Terragrunt generator interface                   |
| POST   | `/tg/suggest` | Generate infrastructure config from user prompt  |

## How It Works

1. User submits a natural language prompt describing their infrastructure needs
2. The app loads a JSON schema defining the valid structure for infrastructure configs
3. OpenAI generates a JSON response constrained to the schema
4. The app parses the response, identifies any `USER_ERROR` fields requiring user input
5. The result is converted to YAML and returned with helpful tips for missing fields

## Project Structure

```
salty-app/
├── main.go              # Application entry point and router setup
├── controllers/         # HTTP handlers
│   ├── tg.go           # Terragrunt generator controller
│   ├── static.go       # Static page handlers
│   └── template.go     # Template rendering utilities
├── models/             # Business logic and services
│   ├── tg.go           # Terragrunt generation service
│   ├── openai_svc.go   # OpenAI API integration
│   └── s3_svc.go       # AWS S3 service
├── views/              # View rendering
├── templates/          # Go HTML templates
└── lb-modules.json     # JSON schema for infrastructure configs
```

## Development

Use `modd` for live reloading during development:
```bash
modd
```

## License

MIT
