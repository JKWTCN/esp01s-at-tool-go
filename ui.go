package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const overlayPage = "overlay"

type MenuItem struct {
	Title       string
	Description string
	Action      func()
}

type FormField struct {
	Key      string
	Label    string
	Default  string
	Password bool
}

type ATCommand struct {
	Command string
	Timeout time.Duration
}

type UI struct {
	app        *tview.Application
	pages      *tview.Pages
	header     *tview.TextView
	deviceInfo *tview.TextView
	logView    *tview.TextView
	menu       *tview.List
	footer     *tview.TextView
	client     *SerialClient
	back       func()
	overlay    bool
	busy       bool
	path       string
	logs       []string
}

func NewUI() *UI {
	ui := &UI{app: tview.NewApplication()}
	ui.app.EnableMouse(true)

	ui.header = tview.NewTextView()
	ui.header.SetDynamicColors(true)
	ui.header.SetTextAlign(tview.AlignCenter)
	ui.header.SetBorder(true)
	ui.header.SetBorderColor(tcell.ColorDarkCyan)

	ui.deviceInfo = tview.NewTextView()
	ui.deviceInfo.SetDynamicColors(true)
	ui.deviceInfo.SetWrap(true)
	ui.deviceInfo.SetBorder(true)
	ui.deviceInfo.SetTitle(" 设备状态 ")
	ui.deviceInfo.SetBorderColor(tcell.ColorDarkCyan)

	ui.logView = tview.NewTextView()
	ui.logView.SetDynamicColors(true)
	ui.logView.SetWrap(true)
	ui.logView.SetScrollable(true)
	ui.logView.SetBorder(true)
	ui.logView.SetTitle(" AT 交互记录 ")
	ui.logView.SetBorderColor(tcell.ColorDarkCyan)

	ui.menu = tview.NewList()
	ui.menu.ShowSecondaryText(true)
	ui.menu.SetBorder(true)
	ui.menu.SetTitle(" 功能菜单 ")
	ui.menu.SetBorderColor(tcell.ColorDarkCyan)
	ui.menu.SetSelectedBackgroundColor(tcell.ColorDarkCyan)
	ui.menu.SetSelectedTextColor(tcell.ColorWhite)
	ui.menu.SetSecondaryTextColor(tcell.ColorGray)

	ui.footer = tview.NewTextView()
	ui.footer.SetDynamicColors(true)
	ui.footer.SetTextAlign(tview.AlignCenter)
	ui.footer.SetText("[gray]↑/↓ 移动  Enter 选择  Esc 返回  Ctrl+C 退出[-]")

	left := tview.NewFlex().SetDirection(tview.FlexRow)
	left.AddItem(ui.deviceInfo, 10, 0, false)
	left.AddItem(ui.logView, 0, 1, false)

	body := tview.NewFlex().SetDirection(tview.FlexColumn)
	body.AddItem(left, 0, 2, false)
	body.AddItem(ui.menu, 0, 3, true)

	root := tview.NewFlex().SetDirection(tview.FlexRow)
	root.AddItem(ui.header, 3, 0, false)
	root.AddItem(body, 0, 1, true)
	root.AddItem(ui.footer, 1, 0, false)

	ui.pages = tview.NewPages()
	ui.pages.AddPage("main", root, true, true)
	ui.app.SetRoot(ui.pages, true)
	ui.app.SetFocus(ui.menu)
	ui.app.SetInputCapture(ui.captureGlobalKeys)
	ui.renderDeviceInfo()

	return ui
}

func (ui *UI) Run(initialPort string, initialBaud int) error {
	if initialPort != "" {
		client, err := OpenSerialClient(initialPort, initialBaud)
		if err != nil {
			return err
		}
		ui.client = client
		result := client.Ensure()
		ui.appendResult("启动通信测试", result)
		ui.showMainMenu()
	} else {
		ui.showPortWizard()
	}

	err := ui.app.Run()
	if ui.client != nil {
		_ = ui.client.Close()
	}
	return err
}

func (ui *UI) captureGlobalKeys(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyCtrlC {
		ui.confirmExit()
		return nil
	}
	if ui.overlay {
		return event
	}
	if event.Key() == tcell.KeyEscape {
		if ui.back != nil && !ui.busy {
			ui.back()
		}
		return nil
	}
	return event
}

func (ui *UI) setHeader(path string) {
	status := "[gray]○ 未连接[-]"
	if ui.client != nil {
		snapshot := ui.client.Snapshot()
		status = fmt.Sprintf("[green]● %s[-]  [gray]│[-]  %d baud", tview.Escape(snapshot.Port), snapshot.Baud)
	}
	if ui.busy {
		status += "  [yellow]处理中…[-]"
	}
	ui.header.SetText(fmt.Sprintf("[aqua::b]ESP-01S AT Console[-]  [gray]›[-]  %s\n%s", tview.Escape(path), status))
}

func (ui *UI) renderDeviceInfo() {
	if ui.client == nil {
		ui.deviceInfo.SetText("[gray]尚未连接设备。\n\n请选择串口和波特率。[-]")
		return
	}
	snapshot := ui.client.Snapshot()
	state := "[gray]○ 等待操作[-]"
	if snapshot.LastOK != nil && *snapshot.LastOK {
		state = "[green]● 上次操作成功[-]"
	} else if snapshot.LastOK != nil {
		state = "[red]● 上次操作失败[-]"
	}
	ui.deviceInfo.SetText(fmt.Sprintf(
		"%s\n\n[aqua]串口：[-]%s\n[aqua]波特率：[-]%d\n[aqua]格式：[-]8-N-1 / CRLF\n\n[aqua]最近指令：[-]\n%s",
		state,
		tview.Escape(snapshot.Port),
		snapshot.Baud,
		tview.Escape(snapshot.LastCommand),
	))
}

func (ui *UI) setMenu(path string, items []MenuItem, back func()) {
	ui.path = path
	ui.back = back
	ui.menu.Clear()
	ui.menu.SetTitle(" 功能菜单 ")
	for _, source := range items {
		item := source
		ui.menu.AddItem(item.Title, item.Description, 0, func() {
			if !ui.busy && item.Action != nil {
				item.Action()
			}
		})
	}
	if back != nil {
		ui.menu.AddItem("← 返回上一级", "也可以按 Esc", 0, back)
	}
	ui.menu.SetCurrentItem(0)
	ui.setHeader(path)
	ui.renderDeviceInfo()
	ui.app.SetFocus(ui.menu)
}

func (ui *UI) appendLog(text string) {
	ui.logs = append(ui.logs, text)
	if len(ui.logs) > 120 {
		ui.logs = ui.logs[len(ui.logs)-120:]
	}
	ui.logView.SetText(strings.Join(ui.logs, "\n\n"))
	ui.logView.ScrollToEnd()
}

func (ui *UI) appendResult(label string, result CommandResult) {
	state := "[red]失败[-]"
	if result.OK {
		state = "[green]成功[-]"
	}
	ui.appendLog(fmt.Sprintf(
		"[aqua::b]%s[-]  %s\n[yellow]▶[-] %s\n%s",
		tview.Escape(label),
		state,
		tview.Escape(result.SafeCommand),
		tview.Escape(result.SafeResponse),
	))
}

func (ui *UI) runCommands(label string, commands ...ATCommand) {
	ui.runOperation(label, func(client *SerialClient) []CommandResult {
		results := make([]CommandResult, 0, len(commands))
		for _, command := range commands {
			timeout := command.Timeout
			if timeout <= 0 {
				timeout = 3 * time.Second
			}
			results = append(results, client.Command(command.Command, timeout))
		}
		return results
	})
}

func (ui *UI) runOperation(label string, operation func(*SerialClient) []CommandResult) {
	if ui.client == nil {
		ui.showError("尚未连接串口")
		return
	}
	if ui.busy {
		return
	}
	ui.busy = true
	ui.setHeader(ui.path + " › 执行操作")
	ui.appendLog(fmt.Sprintf("[yellow]⏳ %s…[-]", tview.Escape(label)))

	client := ui.client
	go func() {
		results := operation(client)
		ui.app.QueueUpdateDraw(func() {
			for _, result := range results {
				ui.appendResult(label, result)
			}
			ui.busy = false
			ui.renderDeviceInfo()
			ui.setHeader(ui.path)
		})
	}()
}

func (ui *UI) showPortWizard() {
	ports, err := ListSerialPorts()
	if err != nil {
		ui.showError(err.Error())
		return
	}
	ui.client = nil
	ui.back = nil
	ui.renderDeviceInfo()
	ui.logs = nil
	ui.logView.SetText("[gray]连接向导 1/2\n\n请选择 ESP-01S 所使用的 USB 转串口设备。[-]")

	items := make([]MenuItem, 0, len(ports)+2)
	for _, source := range ports {
		port := source
		items = append(items, MenuItem{
			Title:       port,
			Description: "使用此串口",
			Action:      func() { ui.showBaudWizard(port) },
		})
	}
	if len(ports) == 0 {
		items = append(items, MenuItem{Title: "未检测到串口", Description: "请检查 USB 转串口驱动"})
	}
	items = append(items,
		MenuItem{Title: "↻ 重新扫描", Action: ui.showPortWizard},
		MenuItem{Title: "退出", Action: ui.confirmExit},
	)
	ui.setMenu("连接向导 › 选择串口", items, nil)
}

func (ui *UI) showBaudWizard(port string) {
	bauds := []int{115200, 9600, 57600, 74880, 38400}
	items := make([]MenuItem, 0, len(bauds)+1)
	for _, source := range bauds {
		baud := source
		description := ""
		if baud == defaultBaud {
			description = "推荐；Ai-Thinker AT 固件默认值"
		} else if baud == 74880 {
			description = "仅用于查看 ROM 启动日志"
		}
		items = append(items, MenuItem{
			Title:       strconv.Itoa(baud),
			Description: description,
			Action:      func() { ui.connectAsync(port, baud) },
		})
	}
	items = append(items, MenuItem{
		Title:       "自定义波特率",
		Description: "输入其他速率",
		Action: func() {
			ui.showForm("自定义波特率", []FormField{{Key: "baud", Label: "波特率", Default: "115200"}}, func(values map[string]string) {
				baud, err := strconv.Atoi(values["baud"])
				if err != nil || baud <= 0 {
					ui.showError("波特率必须是大于 0 的整数")
					return
				}
				ui.connectAsync(port, baud)
			})
		},
	})
	ui.logView.SetText(fmt.Sprintf("[gray]连接向导 2/2\n\n串口：[white]%s[-]\n请选择波特率。[-]", tview.Escape(port)))
	ui.setMenu("连接向导 › 选择波特率", items, ui.showPortWizard)
}

func (ui *UI) connectAsync(port string, baud int) {
	ui.closeOverlay()
	ui.busy = true
	ui.setHeader("正在连接")
	ui.menu.Clear()
	ui.menu.AddItem("正在连接…", fmt.Sprintf("%s @ %d", port, baud), 0, nil)

	go func() {
		client, err := OpenSerialClient(port, baud)
		if err == nil {
			result := client.Ensure()
			ui.app.QueueUpdateDraw(func() {
				if ui.client != nil {
					_ = ui.client.Close()
				}
				ui.client = client
				ui.busy = false
				ui.logs = nil
				ui.appendResult("启动通信测试", result)
				ui.showMainMenu()
			})
			return
		}
		ui.app.QueueUpdateDraw(func() {
			ui.busy = false
			ui.showPortWizard()
			ui.showError(err.Error())
		})
	}()
}

func (ui *UI) showChoice(title string, options []string, done func(int)) {
	list := tview.NewList()
	list.SetBorder(true)
	list.SetTitle(" " + title + " ")
	list.SetBorderColor(tcell.ColorDarkCyan)
	list.SetSelectedBackgroundColor(tcell.ColorDarkCyan)
	for index, source := range options {
		optionIndex := index
		option := source
		list.AddItem(option, "", 0, func() {
			ui.closeOverlay()
			done(optionIndex)
		})
	}
	list.SetDoneFunc(ui.closeOverlay)
	ui.openOverlay(center(62, minInt(len(options)+4, 20), list), list)
}

func (ui *UI) showForm(title string, fields []FormField, done func(map[string]string)) {
	form := tview.NewForm()
	form.SetBorder(true)
	form.SetTitle(" " + title + " ")
	form.SetBorderColor(tcell.ColorDarkCyan)
	inputs := make(map[string]*tview.InputField, len(fields))
	for _, field := range fields {
		input := tview.NewInputField().SetLabel(field.Label + "：").SetText(field.Default).SetFieldWidth(36)
		if field.Password {
			input.SetMaskCharacter('*')
		}
		inputs[field.Key] = input
		form.AddFormItem(input)
	}
	form.AddButton("确认", func() {
		values := make(map[string]string, len(inputs))
		for key, input := range inputs {
			values[key] = input.GetText()
		}
		ui.closeOverlay()
		done(values)
	})
	form.AddButton("取消", ui.closeOverlay)
	form.SetCancelFunc(ui.closeOverlay)
	ui.openOverlay(center(72, minInt(len(fields)*2+8, 22), form), form)
}

func (ui *UI) showError(message string) {
	modal := tview.NewModal().
		SetText("[red]错误[-]\n\n" + tview.Escape(message)).
		AddButtons([]string{"确定"})
	modal.SetDoneFunc(func(_ int, _ string) { ui.closeOverlay() })
	ui.openOverlay(center(72, 12, modal), modal)
}

func (ui *UI) showConfirm(title, message string, confirmed func()) {
	modal := tview.NewModal().
		SetText(fmt.Sprintf("[yellow]%s[-]\n\n%s", tview.Escape(title), tview.Escape(message))).
		AddButtons([]string{"取消", "确认"})
	modal.SetDoneFunc(func(index int, _ string) {
		ui.closeOverlay()
		if index == 1 {
			confirmed()
		}
	})
	ui.openOverlay(center(76, 13, modal), modal)
}

func (ui *UI) confirmExit() {
	ui.showConfirm("退出程序", "确认关闭串口并退出吗？", ui.app.Stop)
}

func (ui *UI) openOverlay(primitive tview.Primitive, focus tview.Primitive) {
	ui.pages.RemovePage(overlayPage)
	ui.pages.AddPage(overlayPage, primitive, true, true)
	ui.overlay = true
	ui.app.SetFocus(focus)
}

func (ui *UI) closeOverlay() {
	ui.pages.RemovePage(overlayPage)
	ui.overlay = false
	ui.app.SetFocus(ui.menu)
}

func center(width, height int, primitive tview.Primitive) tview.Primitive {
	vertical := tview.NewFlex().SetDirection(tview.FlexRow)
	vertical.AddItem(nil, 0, 1, false)
	vertical.AddItem(primitive, height, 0, true)
	vertical.AddItem(nil, 0, 1, false)

	horizontal := tview.NewFlex().SetDirection(tview.FlexColumn)
	horizontal.AddItem(nil, 0, 1, false)
	horizontal.AddItem(vertical, width, 0, true)
	horizontal.AddItem(nil, 0, 1, false)
	return horizontal
}

func minInt(left, right int) int {
	if left < right {
		return left
	}
	return right
}
