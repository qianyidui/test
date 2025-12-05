# React + Go + MySQL Full Stack Application

A modern full-stack application scaffold featuring a React frontend with TypeScript and Vite, a Go backend with Gin, and MySQL database - all orchestrated with Docker Compose for simple local development.

## Tech Stack

### Frontend
- **React 18** with TypeScript
- **Vite** for fast development and optimized builds
- **React Router** for client-side routing
- Centralized API helper for backend communication

### Backend
- **Go 1.24+** with Gin web framework
- **MySQL 8.0** database
- Environment-based configuration loading
- CORS support for local development

### Infrastructure
- **Docker & Docker Compose** for containerized development
- Frontend hot-reload via Vite dev server

## Project Structure

```
.
├── frontend/               # React frontend application
│   ├── src/
│   │   ├── components/    # React components
│   │   ├── pages/         # Page components
│   │   ├── routes/        # Route configuration
│   │   ├── lib/           # Utilities (API client)
│   │   ├── App.tsx        # Root component
│   │   └── main.tsx       # Entry point
│   ├── Dockerfile
│   ├── package.json
│   └── .env.example
│
├── backend/               # Go backend application
│   ├── cmd/
│   │   └── api/          # Application entry point
│   ├── internal/
│   │   ├── config/       # Configuration loading
│   │   ├── handlers/     # HTTP request handlers
│   │   └── server/       # Server setup & routing
│   ├── db/
│   │   └── init/         # Database initialization scripts
│   ├── Dockerfile
│   ├── go.mod
│   └── .env.example
│
├── docker-compose.yml     # Orchestration for all services
├── .env.example           # Example environment variables
└── README.md
```

## Prerequisites

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) or Docker Engine with Docker Compose
- [Node.js 20+](https://nodejs.org/) and npm (for local development)
- [Go 1.24+](https://golang.org/dl/) (for local development)

## Getting Started

### 1. Clone and Configure Environment

```bash
# Clone the repository
git clone <repository-url>
cd <project-directory>

# Copy environment configuration
cp .env.example .env
cp frontend/.env.example frontend/.env
cp backend/.env.example backend/.env

# Edit .env files as needed
```

### 2. Run with Docker Compose

Start all services (frontend, backend, and MySQL) with a single command:

```bash
docker-compose up --build
```

This will:
- Start MySQL on port 3306
- Start the Go backend on port 8080
- Start the React frontend on port 5173

**Access the application:**
- Frontend: http://localhost:5173
- Backend API: http://localhost:8080/api
- Health check: http://localhost:8080/api/health

### 3. Stopping Services

```bash
# Stop all services
docker-compose down

# Stop and remove volumes (deletes database data)
docker-compose down -v
```

## Local Development (Without Docker)

### Backend Setup

```bash
cd backend

# Install dependencies
go mod download

# Run the server
go run cmd/api/main.go
```

The backend will start on http://localhost:8080

### Frontend Setup

```bash
cd frontend

# Install dependencies
npm install

# Start development server
npm run dev
```

The frontend will start on http://localhost:5173

### Database Setup

You'll need a local MySQL instance or use Docker just for MySQL:

```bash
docker run --name mysql -e MYSQL_ROOT_PASSWORD=rootpassword \
  -e MYSQL_DATABASE=app_db -e MYSQL_USER=app -e MYSQL_PASSWORD=app \
  -p 3306:3306 -d mysql:8.0
```

## Environment Variables

### Root `.env` (Docker Compose)

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_ENV` | `development` | Application environment |
| `SERVER_PORT` | `8080` | Backend server port |
| `FRONTEND_PORT` | `5173` | Frontend dev server port |
| `DATABASE_HOST` | `mysql` | MySQL host (use `localhost` for local dev) |
| `DATABASE_PORT` | `3306` | MySQL port |
| `DATABASE_USER` | `app` | MySQL application user |
| `DATABASE_PASSWORD` | `app` | MySQL application password |
| `DATABASE_NAME` | `app_db` | MySQL database name |
| `MYSQL_ROOT_PASSWORD` | `rootpassword` | MySQL root password |
| `VITE_API_BASE_URL` | `http://localhost:8080/api` | API URL for frontend |
| `ALLOW_ORIGINS` | `http://localhost:5173` | Allowed CORS origins |

### Frontend `.env`

| Variable | Default | Description |
|----------|---------|-------------|
| `VITE_API_BASE_URL` | `http://localhost:8080/api` | Backend API base URL |

### Backend `.env`

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_ENV` | `development` | Application environment |
| `SERVER_PORT` | `8080` | Server port |
| `ALLOW_ORIGINS` | `http://localhost:5173` | Allowed CORS origins (comma-separated) |
| `DATABASE_HOST` | `mysql` | MySQL host |
| `DATABASE_PORT` | `3306` | MySQL port |
| `DATABASE_USER` | `app` | MySQL user |
| `DATABASE_PASSWORD` | `app` | MySQL password |
| `DATABASE_NAME` | `app_db` | Database name |

## Available Scripts

### Frontend

```bash
npm run dev        # Start development server
npm run build      # Build for production
npm run preview    # Preview production build
npm run lint       # Run ESLint
```

### Backend

```bash
go run cmd/api/main.go        # Run the server
go build -o server cmd/api    # Build binary
go test ./...                 # Run tests
go fmt ./...                  # Format code
```

## API Endpoints

### Health Check
```
GET /api/health
```

Response:
```json
{
  "status": "ok",
  "message": "API is running"
}
```

## Frontend Pages

- `/` - Home page with API health check
- `/about` - About page
- `*` - 404 Not Found page

## Database Migrations

Place SQL migration scripts in `backend/db/init/` directory. Files are executed in alphabetical order when the MySQL container starts for the first time.

Example (`backend/db/init/001_initial_schema.sql`):
```sql
CREATE TABLE IF NOT EXISTS users (
  id INT PRIMARY KEY AUTO_INCREMENT,
  email VARCHAR(255) UNIQUE NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Troubleshooting

### Port conflicts

If you see port binding errors, another service may be using the default ports. Change the ports in `.env`:
```env
SERVER_PORT=8081
FRONTEND_PORT=5174
DATABASE_PORT=3307
```

### Database connection errors

Ensure MySQL is fully started before the backend attempts to connect. The `docker-compose.yml` includes health checks to handle this.

### Frontend can't reach backend

Verify the `VITE_API_BASE_URL` in `frontend/.env` matches your backend URL.

## Contributing

1. Create a feature branch
2. Make your changes
3. Test locally with Docker Compose
4. Submit a pull request

## License

[MIT](LICENSE)
