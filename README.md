## 设计方案总结

**目标**：单个Go可执行文件，双击启动后在固定端口（如8080）提供浏览器访问的屏幕分享

### 核心架构

```
[屏幕捕获] → [VNC服务/RFB协议] → [WebSocket代理] → [浏览器/noVNC客户端]
                                      ↓
                                [HTTP静态文件服务]
```

### 技术栈

**必需的Go库**：
- `github.com/kbinani/screenshot` - 屏幕捕获
- `github.com/gorilla/websocket` - WebSocket服务
- `embed` (标准库) - 内嵌noVNC静态文件

**可选方案**：
- 方案A：完整实现RFB协议（复杂但独立）
- 方案B：内嵌TightVNC便携版，Go负责管理和代理（简单可靠）

### 核心功能模块

1. **VNC服务器**：监听5900端口，提供RFB协议服务
2. **WebSocket代理**：6080端口接收WS连接，转发到VNC服务器
3. **HTTP服务器**：8080端口提供noVNC网页和WebSocket endpoint
4. **进程管理**：如采用方案B，管理VNC服务器进程生命周期

### 文件结构

```
main.go
/novnc/          (内嵌到二进制)
  - vnc.html
  - core/
  - ...
/vnc-server/     (如采用方案B，内嵌便携版VNC)
```

### 用户体验流程

1. 双击 `screen-share.exe`
2. 程序自动启动所有服务
3. 浏览器访问 `http://[tailscale-ip]:8080`
4. 立即看到屏幕画面

### 关键实现点

- WebSocket到TCP的双向转发
- 优雅的进程清理和错误处理
- Windows防火墙规则提示
- 可选：系统托盘图标显示运行状态

### 推荐优先级

**MVP**：使用方案B（内嵌TightVNC + Go代理），快速可用
**进阶**：实现完整RFB协议，减少依赖
