# SOCKS5 Proxy Server with Web UI

A lightweight SOCKS5 proxy server with a web-based administration interface.

## Features

- SOCKS5 protocol support
- Username/password authentication
- Web-based administration interface
- Real-time status monitoring
- Configuration management
- Responsive design

## Prerequisites

- Go 1.16 or higher
- Node.js and npm (for frontend development, optional)

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/yourusername/socks5-proxy.git
   cd socks5-proxy
   ```

2. Build the application:
   ```bash
   go build -o socks5-proxy ./cmd
   ```

## Configuration

Configuration is stored in `config/config.json` and can be modified directly or through the web interface.

Default configuration:
```json
{
  "proxy_port": 1080,
  "web_port": 8080,
  "username": "admin",
  "password": "password"
}
```

### Environment Variables

You can also configure the application using environment variables:

- `PROXY_PORT`: Port for the SOCKS5 proxy server (default: 1080)
- `WEB_PORT`: Port for the web interface (default: 8080)
- `ADMIN_USERNAME`: Admin username (default: admin)
- `ADMIN_PASSWORD`: Admin password (default: password)

## Usage

### Running the Server

```bash
./socks5-proxy
```

### Accessing the Web Interface

Open your browser and navigate to:
```
http://localhost:8080
```

### Using the SOCKS5 Proxy

Configure your client to use:
- Server: `localhost`
- Port: `1080` (or your configured port)
- Authentication: Username/Password (as configured)

## Security Notes

- Change the default username and password before deploying to production
- The proxy does not encrypt traffic by default
- Consider running behind a reverse proxy with TLS termination for secure remote access

## Development

### Building the Frontend

If you make changes to the frontend files in `web/ui`, you'll need to rebuild them:

```bash
cd web/ui
npm install
npm run build
```

### Testing

Run the test suite:

```bash
go test ./...
```

## License

MIT
"# socks5-proxy" 
