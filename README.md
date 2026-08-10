# ESP-01S AT Console（Go）

面向 Ai-Thinker ESP8266 / ESP-01 / ESP-01S AT 固件的跨平台串口 TUI 配置工具。针对以下固件做了兼容处理：

```text
AT version: 1.2.0.0
SDK version: 1.5.4.1
Ai-Thinker v1.5.4.1-a
```

## 主要功能

- 自动枚举串口，交互选择 COM 口和波特率；
- 左侧显示设备、连接参数和 AT 交互记录，右侧显示功能菜单；
- 使用 `tview/tcell` 差分绘制，方向键滚动不会反复清屏闪烁；
- 支持 Station、SoftAP、Station+SoftAP 三种 Wi-Fi 模式及 CUR/DEF 配置；
- 支持 Wi-Fi 扫描、连接、自动重连、DHCP/静态 IP、SoftAP、SmartConfig、WPS；
- 支持 Ping、TCP 客户端、TCP 服务器、单/多连接、普通/透传模式；
- 支持手动发送任意 AT 指令；
- Wi-Fi 和热点密码在界面、历史记录及固件回显中自动脱敏；
- 串口操作异步执行，TUI 不会因长时间扫描或联网操作停止刷新。

## 环境要求

- Go 1.22 或更高版本；
- Windows、Linux 或 macOS；
- ESP-01S 使用稳定的 3.3V 电源，建议供电能力至少 500mA；
- 正常运行时 GPIO0 不连接 GND。

## 构建

先运行单元测试：

```powershell
go mod download
go test ./...
```

然后构建 Windows 可执行文件：

```powershell
go build -trimpath -ldflags="-s -w" -o esp01s-at-tool.exe .
```

Windows 也可以直接运行：

```powershell
.\build.ps1
```

Linux/macOS：

```bash
go mod download
go build -trimpath -o esp01s-at-tool .
```

## 使用

直接启动并在 TUI 中选择串口与波特率：

```powershell
.\esp01s-at-tool.exe
```

跳过连接向导：

```powershell
.\esp01s-at-tool.exe -port COM3 -baud 115200
```

Linux 示例：

```bash
./esp01s-at-tool -port /dev/ttyUSB0 -baud 115200
```

## 按键

| 按键 | 功能 |
| --- | --- |
| `↑` / `↓` | 移动菜单选项 |
| `Enter` | 确认 |
| `Esc` | 返回上一级或关闭弹窗 |
| `Tab` / `Shift+Tab` | 在表单字段与按钮间切换 |
| `Ctrl+C` | 弹出退出确认 |
| 鼠标滚轮 | 滚动左侧 AT 交互记录（终端支持时） |

## 串口说明

Ai-Thinker AT 固件通常使用 `115200, 8-N-1, CRLF`。ESP8266 ROM 启动日志固定使用 `74880` 波特率；使用 115200 查看启动日志时出现乱码属于正常现象，应用固件启动后的 `ready` 和 AT 指令仍使用 115200。

## 项目结构

```text
.
├── main.go            程序入口及启动参数
├── serial_client.go   串口通信、AT 响应解析、密码脱敏
├── ui.go              双栏 TUI、连接向导、表单和异步任务
├── actions.go         设备、Wi-Fi、TCP/IP 功能菜单
├── serial_client_test.go
│                       AT 转义、脱敏及响应识别测试
├── go.mod             Go 模块与依赖版本
└── build.ps1          Windows 构建脚本
```
