package main

import (
	_ "embed"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/kbinani/screenshot"
)

//go:embed index.html
var indexHTML []byte

const (
	vncPort      = "127.0.0.1:5900"
	wsPort       = ":6080"
	httpPort     = ":8080"
	rfbVersion   = "RFB 003.008\n"
)

var (
	fps = flag.Int("fps", 30, "Screen capture frame rate (1-60, default: 30)")
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type VNCServer struct {
	listener     net.Listener
	clients      map[net.Conn]*VNCClient
	clientsMutex sync.RWMutex
	screenBounds image.Rectangle
	lastScreen   *image.RGBA
	screenMutex  sync.RWMutex
	fps          int
}

type VNCClient struct {
	conn            net.Conn
	width           uint16
	height          uint16
	pixelFormat     PixelFormat
	encodings       []int32
	updateRequested bool
}

type PixelFormat struct {
	BitsPerPixel  uint8
	Depth         uint8
	BigEndian     uint8
	TrueColor     uint8
	RedMax        uint16
	GreenMax      uint16
	BlueMax       uint16
	RedShift      uint8
	GreenShift    uint8
	BlueShift     uint8
}

func NewVNCServer(fps int) (*VNCServer, error) {
	bounds := screenshot.GetDisplayBounds(0)

	return &VNCServer{
		clients:      make(map[net.Conn]*VNCClient),
		screenBounds: bounds,
		fps:          fps,
	}, nil
}

func (s *VNCServer) Start() error {
	listener, err := net.Listen("tcp", vncPort)
	if err != nil {
		return fmt.Errorf("failed to start VNC server: %v", err)
	}
	s.listener = listener

	log.Printf("VNC server listening on %s", vncPort)

	go s.captureScreen()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		go s.handleClient(conn)
	}
}

func (s *VNCServer) captureScreen() {
	ticker := time.NewTicker(time.Second / time.Duration(s.fps))
	defer ticker.Stop()

	for range ticker.C {
		img, err := screenshot.CaptureDisplay(0)
		if err != nil {
			log.Printf("Failed to capture screen: %v", err)
			continue
		}

		s.screenMutex.Lock()
		s.lastScreen = img
		s.screenMutex.Unlock()

		s.sendUpdates()
	}
}

func (s *VNCServer) sendUpdates() {
	s.clientsMutex.RLock()
	defer s.clientsMutex.RUnlock()

	for _, client := range s.clients {
		if client.updateRequested {
			go s.sendFramebufferUpdate(client)
			client.updateRequested = false
		}
	}
}

func (s *VNCServer) handleClient(conn net.Conn) {
	defer conn.Close()

	client := &VNCClient{
		conn:   conn,
		width:  uint16(s.screenBounds.Dx()),
		height: uint16(s.screenBounds.Dy()),
	}

	s.clientsMutex.Lock()
	s.clients[conn] = client
	s.clientsMutex.Unlock()

	defer func() {
		s.clientsMutex.Lock()
		delete(s.clients, conn)
		s.clientsMutex.Unlock()
	}()

	if err := s.doHandshake(client); err != nil {
		log.Printf("Handshake failed: %v", err)
		return
	}

	log.Printf("VNC client connected from %s", conn.RemoteAddr())

	for {
		msgType := make([]byte, 1)
		if _, err := conn.Read(msgType); err != nil {
			return
		}

		switch msgType[0] {
		case 0: // SetPixelFormat
			if err := s.handleSetPixelFormat(client); err != nil {
				return
			}
		case 2: // SetEncodings
			if err := s.handleSetEncodings(client); err != nil {
				return
			}
		case 3: // FramebufferUpdateRequest
			if err := s.handleFramebufferUpdateRequest(client); err != nil {
				return
			}
		case 4: // KeyEvent
			keyData := make([]byte, 7)
			if _, err := conn.Read(keyData); err != nil {
				return
			}
		case 5: // PointerEvent
			pointerData := make([]byte, 5)
			if _, err := conn.Read(pointerData); err != nil {
				return
			}
		case 6: // ClientCutText
			header := make([]byte, 7)
			if _, err := conn.Read(header); err != nil {
				return
			}
			length := binary.BigEndian.Uint32(header[3:7])
			text := make([]byte, length)
			if _, err := conn.Read(text); err != nil {
				return
			}
		}
	}
}

func (s *VNCServer) doHandshake(client *VNCClient) error {
	// ProtocolVersion
	if _, err := client.conn.Write([]byte(rfbVersion)); err != nil {
		return err
	}

	version := make([]byte, 12)
	if _, err := client.conn.Read(version); err != nil {
		return err
	}

	// Security Type: None (1)
	if _, err := client.conn.Write([]byte{1, 1}); err != nil {
		return err
	}

	secType := make([]byte, 1)
	if _, err := client.conn.Read(secType); err != nil {
		return err
	}

	// SecurityResult: OK
	if _, err := client.conn.Write([]byte{0, 0, 0, 0}); err != nil {
		return err
	}

	// ClientInit
	clientInit := make([]byte, 1)
	if _, err := client.conn.Read(clientInit); err != nil {
		return err
	}

	// ServerInit
	serverInit := make([]byte, 24)
	binary.BigEndian.PutUint16(serverInit[0:2], client.width)
	binary.BigEndian.PutUint16(serverInit[2:4], client.height)

	// PixelFormat
	serverInit[4] = 32  // bits-per-pixel
	serverInit[5] = 24  // depth
	serverInit[6] = 0   // big-endian-flag
	serverInit[7] = 1   // true-color-flag
	binary.BigEndian.PutUint16(serverInit[8:10], 255)   // red-max
	binary.BigEndian.PutUint16(serverInit[10:12], 255)  // green-max
	binary.BigEndian.PutUint16(serverInit[12:14], 255)  // blue-max
	serverInit[14] = 16 // red-shift
	serverInit[15] = 8  // green-shift
	serverInit[16] = 0  // blue-shift

	// Name
	name := "ScreenShare"
	binary.BigEndian.PutUint32(serverInit[20:24], uint32(len(name)))

	if _, err := client.conn.Write(serverInit); err != nil {
		return err
	}
	if _, err := client.conn.Write([]byte(name)); err != nil {
		return err
	}

	client.pixelFormat = PixelFormat{
		BitsPerPixel: 32,
		Depth:        24,
		BigEndian:    0,
		TrueColor:    1,
		RedMax:       255,
		GreenMax:     255,
		BlueMax:      255,
		RedShift:     16,
		GreenShift:   8,
		BlueShift:    0,
	}

	return nil
}

func (s *VNCServer) handleSetPixelFormat(client *VNCClient) error {
	data := make([]byte, 19)
	if _, err := client.conn.Read(data); err != nil {
		return err
	}

	client.pixelFormat.BitsPerPixel = data[3]
	client.pixelFormat.Depth = data[4]
	client.pixelFormat.BigEndian = data[5]
	client.pixelFormat.TrueColor = data[6]
	client.pixelFormat.RedMax = binary.BigEndian.Uint16(data[7:9])
	client.pixelFormat.GreenMax = binary.BigEndian.Uint16(data[9:11])
	client.pixelFormat.BlueMax = binary.BigEndian.Uint16(data[11:13])
	client.pixelFormat.RedShift = data[13]
	client.pixelFormat.GreenShift = data[14]
	client.pixelFormat.BlueShift = data[15]

	return nil
}

func (s *VNCServer) handleSetEncodings(client *VNCClient) error {
	header := make([]byte, 3)
	if _, err := client.conn.Read(header); err != nil {
		return err
	}

	numEncodings := binary.BigEndian.Uint16(header[1:3])
	encodings := make([]byte, numEncodings*4)
	if _, err := client.conn.Read(encodings); err != nil {
		return err
	}

	client.encodings = make([]int32, numEncodings)
	for i := uint16(0); i < numEncodings; i++ {
		client.encodings[i] = int32(binary.BigEndian.Uint32(encodings[i*4 : (i+1)*4]))
	}

	return nil
}

func (s *VNCServer) handleFramebufferUpdateRequest(client *VNCClient) error {
	data := make([]byte, 9)
	if _, err := client.conn.Read(data); err != nil {
		return err
	}

	incremental := data[0]
	if incremental == 0 {
		client.updateRequested = true
	} else {
		client.updateRequested = true
	}

	return nil
}

func (s *VNCServer) sendFramebufferUpdate(client *VNCClient) {
	s.screenMutex.RLock()
	img := s.lastScreen
	s.screenMutex.RUnlock()

	if img == nil {
		return
	}

	width := uint16(img.Bounds().Dx())
	height := uint16(img.Bounds().Dy())

	// FramebufferUpdate header
	header := make([]byte, 4)
	header[0] = 0 // message-type
	header[1] = 0 // padding
	binary.BigEndian.PutUint16(header[2:4], 1) // number-of-rectangles

	// Rectangle header
	rectHeader := make([]byte, 12)
	binary.BigEndian.PutUint16(rectHeader[0:2], 0)      // x-position
	binary.BigEndian.PutUint16(rectHeader[2:4], 0)      // y-position
	binary.BigEndian.PutUint16(rectHeader[4:6], width)  // width
	binary.BigEndian.PutUint16(rectHeader[6:8], height) // height
	binary.BigEndian.PutUint32(rectHeader[8:12], 0)     // encoding-type (Raw)

	// Pixel data
	pixelData := make([]byte, int(width)*int(height)*4)
	idx := 0
	for y := 0; y < int(height); y++ {
		for x := 0; x < int(width); x++ {
			c := img.At(x, y)
			r, g, b, _ := c.RGBA()
			pixelData[idx] = byte(b >> 8)
			pixelData[idx+1] = byte(g >> 8)
			pixelData[idx+2] = byte(r >> 8)
			pixelData[idx+3] = 0
			idx += 4
		}
	}

	client.conn.Write(header)
	client.conn.Write(rectHeader)
	client.conn.Write(pixelData)
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	wsConn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	defer wsConn.Close()

	// Connect to VNC server
	vncConn, err := net.Dial("tcp", vncPort)
	if err != nil {
		log.Printf("Failed to connect to VNC server: %v", err)
		return
	}
	defer vncConn.Close()

	log.Printf("WebSocket client connected from %s", r.RemoteAddr)

	// Bidirectional proxy
	done := make(chan struct{})

	// VNC -> WebSocket
	go func() {
		defer close(done)
		buf := make([]byte, 32768)
		for {
			n, err := vncConn.Read(buf)
			if err != nil {
				return
			}
			if err := wsConn.WriteMessage(websocket.BinaryMessage, buf[:n]); err != nil {
				return
			}
		}
	}()

	// WebSocket -> VNC
	go func() {
		for {
			msgType, data, err := wsConn.ReadMessage()
			if err != nil {
				return
			}
			if msgType == websocket.BinaryMessage {
				if _, err := vncConn.Write(data); err != nil {
					return
				}
			}
		}
	}()

	<-done
	log.Printf("WebSocket client disconnected from %s", r.RemoteAddr)
}

func main() {
	// Parse command line flags
	flag.Parse()

	// Validate FPS range
	if *fps < 1 {
		log.Printf("Warning: FPS too low (%d), setting to 1", *fps)
		*fps = 1
	} else if *fps > 60 {
		log.Printf("Warning: FPS too high (%d), limiting to 60", *fps)
		*fps = 60
	}

	log.Printf("Screen capture FPS: %d", *fps)

	// Start VNC server
	vncServer, err := NewVNCServer(*fps)
	if err != nil {
		log.Fatalf("Failed to create VNC server: %v", err)
	}

	go func() {
		if err := vncServer.Start(); err != nil {
			log.Fatalf("VNC server error: %v", err)
		}
	}()

	// Wait for VNC server to start
	time.Sleep(time.Second)

	// Setup HTTP server
	http.HandleFunc("/websockify", handleWebSocket)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write(indexHTML)
	})

	log.Printf("HTTP server starting on http://localhost%s", httpPort)
	log.Printf("WebSocket proxy on ws://localhost%s/websockify", httpPort)
	log.Printf("\nOpen http://localhost%s in your browser to view the screen", httpPort)

	if err := http.ListenAndServe(httpPort, nil); err != nil {
		log.Fatalf("HTTP server error: %v", err)
	}
}
