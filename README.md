# Go JWT Generator

A simple HTTP API service for generating, validating, and parsing JWT (JSON Web Tokens) written in Go.

## Features

- **Generate JWT tokens** with custom claims
- **Validate JWT tokens** and return validation status
- **Parse JWT tokens** to extract claims
- Environment-based configuration
- Clean JSON API responses

## API Endpoints

### Generate JWT Token

**POST** `/generate`

Creates a new JWT token with the provided claims. The `iat` (issued at) and `exp` (expiration) claims are automatically set.

**Request Body:**

```json
{
  "sub": "user123",
  "name": "John Doe"
}
```

**Response:**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Note:** The service automatically adds:

- `iat` - Current timestamp (when token was issued)
- `exp` - Expiration timestamp (1 hour from generation time)

**Important:** Only `sub` and `name` claims from the request body are included in the token. Any additional fields will be ignored.

### Validate JWT Token

**POST** `/validate`

Validates a JWT token and returns whether it's valid.

**Request Body:**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response:**

```json
{
  "valid": true
}
```

### Parse JWT Token

**POST** `/parse`

Parses a JWT token and extracts the claims.

**Request Body:**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response:**

```json
{
  "sub": "user123",
  "name": "John Doe",
  "iat": 1703980800,
  "exp": 1704067200
}
```

## Installation & Setup

1. **Clone the repository:**

   ```bash
   git clone <repository-url>
   cd go-jwt-generator
   ```

2. **Install dependencies:**

   ```bash
   go mod tidy
   ```

3. **Set up environment variables:**

   ```bash
   cp env.example .env
   ```

   Edit `.env` with your configuration:

   ```
   PORT=8080
   JWT_SECRET=your-super-secret-jwt-key-here
   ```

4. **Run the application:**
   ```bash
   go run main.go
   ```

The server will start on port 8080 (or the port specified in your `.env` file).

## Configuration

| Environment Variable | Description                | Default  |
| -------------------- | -------------------------- | -------- |
| `PORT`               | Server port                | `8080`   |
| `JWT_SECRET`         | Secret key for JWT signing | Required |

## JWT Claims

The service handles the following standard JWT claims:

- **`sub`** (Subject) - Identifies the subject (usually user ID)
- **`name`** - User's name
- **`iat`** (Issued At) - When the token was issued (Unix timestamp)
- **`exp`** (Expiration Time) - When the token expires (Unix timestamp)

Additional claims in the JWT will be ignored during parsing.

## Development

### Hot Reload (Optional)

If you have [Air](https://github.com/cosmtrek/air) installed, you can use hot reload during development:

```bash
air
```

## Error Handling

- **400 Bad Request** - Invalid JSON in request body
- **500 Internal Server Error** - Missing JWT_SECRET environment variable
- **200 OK** - All JWT operations return 200 with appropriate JSON response

## Security Notes

- Keep your `JWT_SECRET` secure and never commit it to version control
- The `.env` file is included in `.gitignore` for security
- JWT tokens are signed with HS256 algorithm
- Tokens expire after 1 hour by default

## License

This project is open source and available under the [MIT License](LICENSE).
