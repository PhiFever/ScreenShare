# Screen Share - Usage Guide

A simple, single-binary screen sharing application written in Go that allows you to view your screen remotely via a web browser.

## Features

- Single executable file, no dependencies
- Built-in VNC server with RFB protocol implementation
- WebSocket proxy for browser connectivity
- Embedded HTML5 client
- Configurable frame rate (1-60 FPS, default: 30 FPS)
- Real-time screen capture
- Works across local network and Tailscale

## Quick Start

### 1. Build the application (already done)
```bash
go build -o screenshare
```

### 2. Run the application

**Default (30 FPS):**
```bash
./screenshare
```

**Custom FPS (1-60):**
```bash
# 60 FPS for maximum smoothness
./screenshare -fps 60

# 15 FPS for lower bandwidth
./screenshare -fps 15

# View help
./screenshare -h
```

You should see output like:
```
Screen capture FPS: 30
VNC server listening on 127.0.0.1:5900
HTTP server starting on http://localhost:8080
WebSocket proxy on ws://localhost:8080/websockify

Open http://localhost:8080 in your browser to view the screen
```

### 3. Access from browser

**Local access:**
```
http://localhost:8080
```

**Remote access (via Tailscale or local network):**
```
http://[your-ip]:8080
```

Find your IP address with:
```bash
# Linux/Mac
hostname -I

# Or for Tailscale IP
tailscale ip -4
```

## Architecture

```
[Screen Capture] → [VNC Server:5900] → [WebSocket Proxy] → [Browser Client:8080]
                                              ↓
                                        [HTTP Server]
```

### Components:

1. **VNC Server (Port 5900)**: Implements RFB protocol, captures screen at 10 FPS
2. **WebSocket Proxy (Port 8080/websockify)**: Bridges WebSocket and TCP VNC connections
3. **HTTP Server (Port 8080)**: Serves the HTML5 client interface
4. **Screen Capture**: Uses platform-specific APIs to capture screen continuously

## Client Features

The web interface includes:
- Real-time screen streaming
- Connection status indicator
- FPS counter
- Connect/Disconnect controls
- Manual refresh button
- Responsive design

## Network Requirements

### Linux Firewall (if needed)
```bash
sudo ufw allow 8080/tcp
```

### Accessing via Tailscale

1. Install Tailscale on both devices
2. Run the application on the server
3. Access from any device: `http://[tailscale-ip]:8080`

## Troubleshooting

### "Failed to capture screen"
- On Linux, ensure X11 or Wayland display server is running
- Check `$DISPLAY` environment variable is set

### "Cannot connect to VNC server"
- Ensure port 5900 is not used by another application
- Check with: `netstat -tuln | grep 5900`

### "WebSocket connection failed"
- Verify firewall allows port 8080
- Check browser console for detailed errors

### Performance Issues
- Reduce screen resolution
- Close unnecessary applications
- Check network bandwidth

## Development

### Project Structure
```
.
├── main.go         # Main application with VNC server and proxy
├── index.html      # Embedded HTML5 client
├── go.mod          # Go module definition
└── README.md       # Design documentation
```

### Key Dependencies
- `github.com/kbinani/screenshot` - Cross-platform screen capture
- `github.com/gorilla/websocket` - WebSocket implementation

## Technical Details

### RFB Protocol Implementation
- Version: RFB 3.8
- Security: None (Type 1) - for local/trusted networks only
- Encoding: Raw (Type 0) - uncompressed pixel data
- Pixel Format: 32-bit RGBA

### Screen Capture
- Frame Rate: Configurable via `-fps` flag (1-60 FPS, default: 30)
- Format: RGBA 32-bit
- Platform: Cross-platform (Linux, Windows, macOS)

### Performance Tuning
- **Low bandwidth**: Use `-fps 10` or `-fps 15`
- **Balanced**: Use default `-fps 30`
- **Maximum smoothness**: Use `-fps 60` (requires good network)

## Security Notes

This application is designed for trusted networks (local or Tailscale).

**Security considerations:**
- No authentication by default
- No encryption on VNC connection
- Recommended for use over Tailscale or trusted local networks only

For production use, consider adding:
- VNC password authentication
- TLS/SSL encryption
- Rate limiting
- Access control lists

## License

This is a demonstration project. Use and modify as needed.
