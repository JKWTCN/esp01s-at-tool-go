package main

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

func (ui *UI) showMainMenu() {
	ui.setMenu("主菜单", []MenuItem{
		{Title: "设备与串口", Description: "通信测试、固件、UART、复位", Action: ui.showDeviceMenu},
		{Title: "Wi-Fi 配置", Description: "模式、连接、SoftAP、IP、配网", Action: ui.showWiFiMenu},
		{Title: "TCP/IP 配置与测试", Description: "Ping、客户端、服务器、透传", Action: ui.showNetworkMenu},
		{Title: "手动 AT 指令终端", Description: "发送任意 AT 指令", Action: ui.manualCommand},
		{Title: "重新选择串口", Description: "关闭当前连接并返回连接向导", Action: ui.reconnect},
		{Title: "退出", Description: "关闭串口并退出程序", Action: ui.confirmExit},
	}, nil)
}

func (ui *UI) showDeviceMenu() {
	ui.setMenu("设备与串口", []MenuItem{
		{Title: "测试 AT 通信", Description: "发送 AT 并等待 OK", Action: func() { ui.runCommands("AT 通信测试", ATCommand{Command: "AT"}) }},
		{Title: "查看固件版本", Description: "AT+GMR", Action: func() { ui.runCommands("固件版本", ATCommand{Command: "AT+GMR"}) }},
		{Title: "查询 UART 配置", Description: "当前与默认串口参数", Action: func() {
			ui.runCommands("UART 配置", ATCommand{Command: "AT+UART_CUR?"}, ATCommand{Command: "AT+UART_DEF?"})
		}},
		{Title: "开启/关闭 AT 指令回显", Description: "ATE1 / ATE0", Action: ui.setEcho},
		{Title: "查询剩余内存", Description: "AT+SYSRAM?", Action: func() { ui.runCommands("剩余内存", ATCommand{Command: "AT+SYSRAM?"}) }},
		{Title: "复位模块", Description: "AT+RST", Action: func() {
			ui.runCommands("复位模块", ATCommand{Command: "AT+RST", Timeout: 7 * time.Second})
		}},
		{Title: "恢复出厂设置", Description: "清除保存的配置并重启", Action: ui.restoreFactory},
	}, ui.showMainMenu)
}

func (ui *UI) showWiFiMenu() {
	ui.setMenu("Wi-Fi 配置", []MenuItem{
		{Title: "查询当前/默认 Wi-Fi 模式", Description: "Station、SoftAP 或共存", Action: ui.queryWiFiMode},
		{Title: "设置当前 Wi-Fi 模式（CUR）", Description: "重启后不保留", Action: func() { ui.setWiFiMode(false) }},
		{Title: "设置并保存 Wi-Fi 模式（DEF）", Description: "写入 Flash", Action: func() { ui.setWiFiMode(true) }},
		{Title: "扫描附近 2.4GHz Wi-Fi", Description: "AT+CWLAP", Action: ui.scanWiFi},
		{Title: "临时连接 Wi-Fi（CUR）", Description: "密码不会保存", Action: func() { ui.connectWiFi(false) }},
		{Title: "连接并保存 Wi-Fi（DEF）", Description: "重启后自动使用", Action: func() { ui.connectWiFi(true) }},
		{Title: "查询已连接 Wi-Fi、IP 和状态", Description: "CWJAP、CIFSR、CIPSTATUS", Action: ui.queryConnection},
		{Title: "断开 Wi-Fi", Description: "AT+CWQAP", Action: func() { ui.runCommands("断开 Wi-Fi", ATCommand{Command: "AT+CWQAP", Timeout: 8 * time.Second}) }},
		{Title: "设置开机自动连接", Description: "AT+CWAUTOCONN", Action: ui.setAutoConnect},
		{Title: "查询 SoftAP 热点配置", Description: "当前与默认热点参数", Action: ui.querySoftAP},
		{Title: "临时配置 SoftAP 热点（CUR）", Description: "重启后不保留", Action: func() { ui.configureSoftAP(false) }},
		{Title: "配置并保存 SoftAP 热点（DEF）", Description: "写入 Flash", Action: func() { ui.configureSoftAP(true) }},
		{Title: "查看连接到热点的客户端", Description: "AT+CWLIF", Action: func() { ui.runCommands("热点客户端", ATCommand{Command: "AT+CWLIF"}) }},
		{Title: "查询 Station/SoftAP 的 IP 与 MAC", Description: "四组地址信息", Action: ui.queryWiFiAddresses},
		{Title: "临时配置 Station DHCP/静态 IP", Description: "CUR", Action: func() { ui.configureStationIP(false) }},
		{Title: "配置并保存 Station DHCP/静态 IP", Description: "DEF", Action: func() { ui.configureStationIP(true) }},
		{Title: "SmartConfig 配网", Description: "启动或停止 SmartConfig", Action: ui.smartConfig},
		{Title: "WPS 配网", Description: "启动或停止 WPS", Action: ui.wpsConfig},
	}, ui.showMainMenu)
}

func (ui *UI) showNetworkMenu() {
	ui.setMenu("TCP/IP 配置与测试", []MenuItem{
		{Title: "查询 IP 和连接状态", Description: "CIFSR / CIPSTATUS", Action: func() {
			ui.runCommands("网络状态", ATCommand{Command: "AT+CIFSR"}, ATCommand{Command: "AT+CIPSTATUS"})
		}},
		{Title: "Ping 主机", Description: "测试 DNS 与网络连通性", Action: ui.pingHost},
		{Title: "测试 TCP 客户端连接", Description: "建立连接后自动关闭", Action: ui.testTCP},
		{Title: "设置单连接/多连接模式", Description: "CIPMUX=0 / 1", Action: ui.setConnectionMode},
		{Title: "查询连接模式", Description: "AT+CIPMUX?", Action: func() { ui.runCommands("连接模式", ATCommand{Command: "AT+CIPMUX?"}) }},
		{Title: "启动/停止 TCP 服务器", Description: "AT+CIPSERVER", Action: ui.controlTCPServer},
		{Title: "设置 TCP 服务器超时", Description: "0～7200 秒", Action: ui.setServerTimeout},
		{Title: "查询 TCP 服务器超时", Description: "AT+CIPSTO?", Action: func() { ui.runCommands("服务器超时", ATCommand{Command: "AT+CIPSTO?"}) }},
		{Title: "设置普通/透传模式", Description: "CIPMODE=0 / 1", Action: ui.setTransferMode},
		{Title: "查询传输模式", Description: "AT+CIPMODE?", Action: func() { ui.runCommands("传输模式", ATCommand{Command: "AT+CIPMODE?"}) }},
		{Title: "关闭当前连接", Description: "AT+CIPCLOSE", Action: func() { ui.runCommands("关闭连接", ATCommand{Command: "AT+CIPCLOSE", Timeout: 5 * time.Second}) }},
	}, ui.showMainMenu)
}

func (ui *UI) setEcho() {
	ui.showChoice("AT 指令回显", []string{"开启回显（ATE1）", "关闭回显（ATE0）"}, func(index int) {
		command := "ATE1"
		if index == 1 {
			command = "ATE0"
		}
		ui.runCommands("AT 指令回显", ATCommand{Command: command})
	})
}

func (ui *UI) restoreFactory() {
	ui.showConfirm("恢复出厂设置", "这会清除保存在 Flash 中的 Wi-Fi、网络及其他 AT 配置，并重新启动模块。", func() {
		ui.runCommands("恢复出厂设置", ATCommand{Command: "AT+RESTORE", Timeout: 10 * time.Second})
	})
}

func (ui *UI) queryWiFiMode() {
	ui.runOperation("Wi-Fi 模式", func(client *SerialClient) []CommandResult {
		current := client.Command("AT+CWMODE_CUR?", 3*time.Second)
		results := []CommandResult{current}
		if !current.OK {
			results = append(results, client.Command("AT+CWMODE?", 3*time.Second))
		}
		results = append(results, client.Command("AT+CWMODE_DEF?", 3*time.Second))
		return results
	})
}

func (ui *UI) setWiFiMode(persistent bool) {
	ui.showChoice("设置 Wi-Fi 模式", []string{
		"Station 客户端模式",
		"SoftAP 热点模式",
		"Station + SoftAP 共存模式",
	}, func(index int) {
		mode := index + 1
		if persistent {
			ui.runCommands("保存 Wi-Fi 模式", ATCommand{Command: fmt.Sprintf("AT+CWMODE_DEF=%d", mode)})
			return
		}
		ui.runOperation("设置当前 Wi-Fi 模式", func(client *SerialClient) []CommandResult {
			first := client.Command(fmt.Sprintf("AT+CWMODE_CUR=%d", mode), 3*time.Second)
			if first.OK {
				return []CommandResult{first}
			}
			return []CommandResult{first, client.Command(fmt.Sprintf("AT+CWMODE=%d", mode), 3*time.Second)}
		})
	})
}

func (ui *UI) scanWiFi() {
	ui.runCommands("扫描 Wi-Fi",
		ATCommand{Command: "AT+CWMODE_CUR=1"},
		ATCommand{Command: "AT+CWLAP", Timeout: 18 * time.Second},
	)
}

func (ui *UI) connectWiFi(persistent bool) {
	ui.showForm("连接 2.4GHz Wi-Fi", []FormField{
		{Key: "ssid", Label: "SSID"},
		{Key: "password", Label: "密码", Password: true},
	}, func(values map[string]string) {
		ssid := strings.TrimSpace(values["ssid"])
		if ssid == "" {
			ui.showError("SSID 不能为空")
			return
		}
		suffix := "CUR"
		if persistent {
			suffix = "DEF"
		}
		join := fmt.Sprintf(`AT+CWJAP_%s="%s","%s"`, suffix, atEscape(ssid), atEscape(values["password"]))
		ui.runOperation("连接 Wi-Fi", func(client *SerialClient) []CommandResult {
			results := []CommandResult{client.Command("AT+CWMODE_"+suffix+"=1", 4*time.Second)}
			joined := client.Command(join, 35*time.Second)
			results = append(results, joined)
			if !joined.OK && !persistent {
				legacy := fmt.Sprintf(`AT+CWJAP="%s","%s"`, atEscape(ssid), atEscape(values["password"]))
				results = append(results, client.Command(legacy, 35*time.Second))
			}
			results = append(results, client.Command("AT+CIFSR", 5*time.Second))
			return results
		})
	})
}

func (ui *UI) queryConnection() {
	ui.runOperation("Wi-Fi 与网络状态", func(client *SerialClient) []CommandResult {
		joined := client.Command("AT+CWJAP_CUR?", 4*time.Second)
		results := []CommandResult{joined}
		if !joined.OK {
			results = append(results, client.Command("AT+CWJAP?", 4*time.Second))
		}
		results = append(results,
			client.Command("AT+CIFSR", 4*time.Second),
			client.Command("AT+CIPSTATUS", 4*time.Second),
		)
		return results
	})
}

func (ui *UI) setAutoConnect() {
	ui.showChoice("开机自动连接", []string{"启用自动连接", "禁用自动连接"}, func(index int) {
		value := 1
		if index == 1 {
			value = 0
		}
		ui.runCommands("自动连接", ATCommand{Command: fmt.Sprintf("AT+CWAUTOCONN=%d", value)})
	})
}

func (ui *UI) querySoftAP() {
	ui.runOperation("SoftAP 配置", func(client *SerialClient) []CommandResult {
		current := client.Command("AT+CWSAP_CUR?", 4*time.Second)
		results := []CommandResult{current}
		if !current.OK {
			results = append(results, client.Command("AT+CWSAP?", 4*time.Second))
		}
		results = append(results, client.Command("AT+CWSAP_DEF?", 4*time.Second))
		return results
	})
}

func (ui *UI) configureSoftAP(persistent bool) {
	ui.showChoice("热点工作模式", []string{"仅 SoftAP 热点模式", "Station + SoftAP 共存模式"}, func(index int) {
		mode := 2
		if index == 1 {
			mode = 3
		}
		ui.showForm("配置 SoftAP 热点", []FormField{
			{Key: "ssid", Label: "热点名称", Default: "ESP01S"},
			{Key: "password", Label: "热点密码", Password: true},
			{Key: "channel", Label: "信道", Default: "6"},
		}, func(values map[string]string) {
			ssid := strings.TrimSpace(values["ssid"])
			password := values["password"]
			channel, err := strconv.Atoi(values["channel"])
			if ssid == "" {
				ui.showError("热点名称不能为空")
				return
			}
			if len(password) < 8 {
				ui.showError("WPA2 密码至少需要 8 个字符")
				return
			}
			if err != nil || channel < 1 || channel > 13 {
				ui.showError("信道必须在 1～13 之间")
				return
			}
			suffix := "CUR"
			if persistent {
				suffix = "DEF"
			}
			ui.runCommands("配置 SoftAP",
				ATCommand{Command: fmt.Sprintf("AT+CWMODE_%s=%d", suffix, mode)},
				ATCommand{Command: fmt.Sprintf(`AT+CWSAP_%s="%s","%s",%d,3`, suffix, atEscape(ssid), atEscape(password), channel), Timeout: 8 * time.Second},
			)
		})
	})
}

func (ui *UI) queryWiFiAddresses() {
	ui.runCommands("IP 与 MAC 地址",
		ATCommand{Command: "AT+CIPSTAMAC_CUR?"},
		ATCommand{Command: "AT+CIPAPMAC_CUR?"},
		ATCommand{Command: "AT+CIPSTA_CUR?"},
		ATCommand{Command: "AT+CIPAP_CUR?"},
	)
}

func (ui *UI) configureStationIP(persistent bool) {
	ui.showChoice("Station IP 配置", []string{"自动获取 IP（DHCP）", "使用静态 IP"}, func(index int) {
		suffix := "CUR"
		if persistent {
			suffix = "DEF"
		}
		if index == 0 {
			ui.runCommands("启用 DHCP", ATCommand{Command: fmt.Sprintf("AT+CWDHCP_%s=1,1", suffix)})
			return
		}
		ui.showForm("Station 静态 IP", []FormField{
			{Key: "ip", Label: "IP 地址", Default: "192.168.1.100"},
			{Key: "gateway", Label: "网关", Default: "192.168.1.1"},
			{Key: "netmask", Label: "子网掩码", Default: "255.255.255.0"},
		}, func(values map[string]string) {
			if net.ParseIP(values["ip"]) == nil || net.ParseIP(values["gateway"]) == nil || net.ParseIP(values["netmask"]) == nil {
				ui.showError("IP 地址、网关或子网掩码格式不正确")
				return
			}
			ui.runCommands("设置静态 IP",
				ATCommand{Command: fmt.Sprintf("AT+CWDHCP_%s=1,0", suffix)},
				ATCommand{Command: fmt.Sprintf(`AT+CIPSTA_%s="%s","%s","%s"`, suffix, atEscape(values["ip"]), atEscape(values["gateway"]), atEscape(values["netmask"]))},
			)
		})
	})
}

func (ui *UI) smartConfig() {
	ui.showChoice("SmartConfig 配网", []string{"启动 SmartConfig", "停止 SmartConfig"}, func(index int) {
		if index == 0 {
			ui.runCommands("启动 SmartConfig", ATCommand{Command: "AT+CWMODE_CUR=1"}, ATCommand{Command: "AT+CWSTARTSMART", Timeout: 10 * time.Second})
		} else {
			ui.runCommands("停止 SmartConfig", ATCommand{Command: "AT+CWSTOPSMART"})
		}
	})
}

func (ui *UI) wpsConfig() {
	ui.showChoice("WPS 配网", []string{"启动 WPS", "停止 WPS"}, func(index int) {
		if index == 0 {
			ui.runCommands("启动 WPS", ATCommand{Command: "AT+CWMODE_CUR=1"}, ATCommand{Command: "AT+WPS=1", Timeout: 18 * time.Second})
		} else {
			ui.runCommands("停止 WPS", ATCommand{Command: "AT+WPS=0"})
		}
	})
}

func (ui *UI) pingHost() {
	ui.showForm("Ping 主机", []FormField{{Key: "host", Label: "主机名或 IP", Default: "example.com"}}, func(values map[string]string) {
		host := strings.TrimSpace(values["host"])
		if host == "" {
			ui.showError("主机名不能为空")
			return
		}
		ui.runCommands("Ping", ATCommand{Command: fmt.Sprintf(`AT+PING="%s"`, atEscape(host)), Timeout: 18 * time.Second})
	})
}

func (ui *UI) testTCP() {
	ui.showForm("TCP 客户端连接测试", []FormField{
		{Key: "host", Label: "服务器", Default: "example.com"},
		{Key: "port", Label: "端口", Default: "80"},
	}, func(values map[string]string) {
		port, err := parsePort(values["port"])
		if err != nil {
			ui.showError(err.Error())
			return
		}
		host := strings.TrimSpace(values["host"])
		if host == "" {
			ui.showError("服务器不能为空")
			return
		}
		ui.runCommands("TCP 客户端测试",
			ATCommand{Command: "AT+CIPMUX=0"},
			ATCommand{Command: fmt.Sprintf(`AT+CIPSTART="TCP","%s",%d`, atEscape(host), port), Timeout: 18 * time.Second},
			ATCommand{Command: "AT+CIPCLOSE", Timeout: 6 * time.Second},
		)
	})
}

func (ui *UI) setConnectionMode() {
	ui.showChoice("TCP/UDP 连接模式", []string{"单连接模式（CIPMUX=0）", "多连接模式（CIPMUX=1）"}, func(index int) {
		ui.runCommands("连接模式", ATCommand{Command: fmt.Sprintf("AT+CIPMUX=%d", index)})
	})
}

func (ui *UI) controlTCPServer() {
	ui.showChoice("TCP 服务器", []string{"启动 TCP 服务器", "停止 TCP 服务器"}, func(index int) {
		if index == 1 {
			ui.runCommands("停止 TCP 服务器", ATCommand{Command: "AT+CIPSERVER=0", Timeout: 8 * time.Second})
			return
		}
		ui.showForm("启动 TCP 服务器", []FormField{{Key: "port", Label: "监听端口", Default: "8080"}}, func(values map[string]string) {
			port, err := parsePort(values["port"])
			if err != nil {
				ui.showError(err.Error())
				return
			}
			ui.runCommands("启动 TCP 服务器",
				ATCommand{Command: "AT+CIPMUX=1"},
				ATCommand{Command: fmt.Sprintf("AT+CIPSERVER=1,%d", port), Timeout: 8 * time.Second},
			)
		})
	})
}

func (ui *UI) setServerTimeout() {
	ui.showForm("TCP 服务器超时", []FormField{{Key: "timeout", Label: "秒数（0～7200）", Default: "300"}}, func(values map[string]string) {
		seconds, err := strconv.Atoi(strings.TrimSpace(values["timeout"]))
		if err != nil || seconds < 0 || seconds > 7200 {
			ui.showError("超时必须是 0～7200 之间的整数")
			return
		}
		ui.runCommands("服务器超时", ATCommand{Command: fmt.Sprintf("AT+CIPSTO=%d", seconds)})
	})
}

func (ui *UI) setTransferMode() {
	ui.showChoice("数据传输模式", []string{"普通传输模式（CIPMODE=0）", "透传模式（CIPMODE=1）"}, func(index int) {
		ui.runCommands("传输模式", ATCommand{Command: fmt.Sprintf("AT+CIPMODE=%d", index)})
	})
}

func (ui *UI) manualCommand() {
	ui.showForm("手动发送 AT 指令", []FormField{{Key: "command", Label: "指令", Default: "AT"}}, func(values map[string]string) {
		command := strings.TrimSpace(values["command"])
		if command == "" {
			ui.showError("指令不能为空")
			return
		}
		ui.runCommands("手动 AT 指令", ATCommand{Command: command, Timeout: 30 * time.Second})
	})
}

func (ui *UI) reconnect() {
	ui.showConfirm("重新选择串口", "当前串口连接将被关闭。", func() {
		if ui.client != nil {
			_ = ui.client.Close()
			ui.client = nil
		}
		ui.showPortWizard()
	})
}

func parsePort(text string) (int, error) {
	port, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("端口必须是 1～65535 之间的整数")
	}
	return port, nil
}
