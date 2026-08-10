package main

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.bug.st/serial"
)

const defaultBaud = 115200

var secretPattern = regexp.MustCompile(
	`(?i)(AT\+CW(?:JAP|SAP)(?:_CUR|_DEF)?="(?:\\.|[^"\\])*",")` +
		`(?:\\.|[^"\\])*"`,
)

type CommandResult struct {
	Command      string
	Response     string
	SafeCommand  string
	SafeResponse string
	OK           bool
}

type ClientSnapshot struct {
	Port         string
	Baud         int
	LastCommand  string
	LastResponse string
	LastOK       *bool
}

type SerialClient struct {
	mu           sync.Mutex
	port         serial.Port
	portName     string
	baud         int
	lastCommand  string
	lastResponse string
	lastOK       *bool
}

func ListSerialPorts() ([]string, error) {
	ports, err := serial.GetPortsList()
	if err != nil {
		return nil, fmt.Errorf("枚举串口失败: %w", err)
	}
	return ports, nil
}

func OpenSerialClient(portName string, baud int) (*SerialClient, error) {
	mode := &serial.Mode{
		BaudRate:          baud,
		DataBits:          8,
		Parity:            serial.NoParity,
		StopBits:          serial.OneStopBit,
		InitialStatusBits: &serial.ModemOutputBits{DTR: false, RTS: false},
	}
	port, err := serial.Open(portName, mode)
	if err != nil {
		return nil, fmt.Errorf("打开 %s 失败: %w", portName, err)
	}

	client := &SerialClient{
		port:         port,
		portName:     portName,
		baud:         baud,
		lastCommand:  "尚未执行",
		lastResponse: "等待操作",
	}

	if err := port.SetReadTimeout(50 * time.Millisecond); err != nil {
		_ = port.Close()
		return nil, fmt.Errorf("设置串口超时失败: %w", err)
	}

	// 某些下载器会通过 DTR/RTS 控制 ESP8266 复位。撤销信号并等待启动完成。
	_ = port.SetDTR(false)
	_ = port.SetRTS(false)
	client.waitUntilReadyAfterOpen(2500 * time.Millisecond)

	return client, nil
}

func (c *SerialClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.port == nil {
		return nil
	}
	err := c.port.Close()
	c.port = nil
	return err
}

func (c *SerialClient) Snapshot() ClientSnapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return ClientSnapshot{
		Port:         c.portName,
		Baud:         c.baud,
		LastCommand:  c.lastCommand,
		LastResponse: c.lastResponse,
		LastOK:       c.lastOK,
	}
}

func (c *SerialClient) waitUntilReadyAfterOpen(timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	buffer := make([]byte, 256)
	var received bytes.Buffer
	lastData := time.Now()

	for time.Now().Before(deadline) {
		n, err := c.port.Read(buffer)
		if err != nil {
			break
		}
		if n > 0 {
			received.Write(buffer[:n])
			lastData = time.Now()
			if bytes.Contains(bytes.ToLower(received.Bytes()), []byte("ready")) {
				time.Sleep(200 * time.Millisecond)
				break
			}
		} else if received.Len() > 0 && time.Since(lastData) >= 400*time.Millisecond {
			break
		}
	}
	_ = c.port.ResetInputBuffer()
}

func (c *SerialClient) Ensure() CommandResult {
	var result CommandResult
	for attempt := 0; attempt < 3; attempt++ {
		result = c.Command("AT", 1500*time.Millisecond)
		if result.OK {
			return result
		}
		if strings.Contains(strings.ToLower(result.Response), "ready") {
			time.Sleep(1500 * time.Millisecond)
			_ = c.port.ResetInputBuffer()
		} else {
			time.Sleep(300 * time.Millisecond)
		}
	}
	return result
}

func (c *SerialClient) Command(command string, timeout time.Duration) CommandResult {
	c.mu.Lock()
	defer c.mu.Unlock()

	safeCommand := RedactSecrets(command)
	result := CommandResult{Command: command, SafeCommand: safeCommand}
	if c.port == nil {
		result.Response = "串口未连接"
		result.SafeResponse = result.Response
		c.remember(result)
		return result
	}

	time.Sleep(80 * time.Millisecond)
	_ = c.port.ResetInputBuffer()
	if err := writeAll(c.port, []byte(command+"\r\n")); err != nil {
		result.Response = fmt.Sprintf("写入失败: %v", err)
		result.SafeResponse = result.Response
		c.remember(result)
		return result
	}

	deadline := time.Now().Add(timeout)
	readBuffer := make([]byte, 512)
	var response bytes.Buffer
	var terminatorSeen time.Time

	for time.Now().Before(deadline) {
		n, err := c.port.Read(readBuffer)
		if err != nil {
			result.Response = response.String() + fmt.Sprintf("\n读取失败: %v", err)
			result.SafeResponse = RedactSecrets(strings.TrimSpace(result.Response))
			c.remember(result)
			return result
		}
		if n > 0 {
			response.Write(readBuffer[:n])
			if containsTerminator(response.String()) && terminatorSeen.IsZero() {
				terminatorSeen = time.Now()
			}
			continue
		}
		if !terminatorSeen.IsZero() && time.Since(terminatorSeen) >= 150*time.Millisecond {
			break
		}
	}

	result.Response = strings.Trim(response.String(), "\r\n")
	result.SafeResponse = RedactSecrets(result.Response)
	result.OK = isSuccessfulResponse(result.Response)
	if result.SafeResponse == "" {
		result.SafeResponse = "（超时：没有收到响应）"
	}
	c.remember(result)
	return result
}

func (c *SerialClient) remember(result CommandResult) {
	c.lastCommand = result.SafeCommand
	c.lastResponse = result.SafeResponse
	ok := result.OK
	c.lastOK = &ok
}

func writeAll(port serial.Port, data []byte) error {
	for len(data) > 0 {
		n, err := port.Write(data)
		if err != nil {
			return err
		}
		if n <= 0 {
			return fmt.Errorf("串口写入返回 0 字节")
		}
		data = data[n:]
	}
	return nil
}

func containsTerminator(response string) bool {
	for _, line := range strings.Split(strings.ReplaceAll(response, "\r", ""), "\n") {
		switch strings.TrimSpace(line) {
		case "OK", "ERROR", "FAIL", "SEND OK", "SEND FAIL":
			return true
		}
	}
	return false
}

func isSuccessfulResponse(response string) bool {
	for _, line := range strings.Split(strings.ReplaceAll(response, "\r", ""), "\n") {
		switch strings.TrimSpace(line) {
		case "OK", "SEND OK":
			return true
		}
	}
	return false
}

func RedactSecrets(text string) string {
	return secretPattern.ReplaceAllString(text, `${1}******"`)
}

func atEscape(value string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`,`, `\,`,
		`"`, `\"`,
	)
	return replacer.Replace(value)
}
