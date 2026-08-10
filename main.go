package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	port := flag.String("port", "", "串口名称，例如 COM3 或 /dev/ttyUSB0")
	baud := flag.Int("baud", 115200, "串口波特率")
	flag.Parse()

	if *baud <= 0 {
		fmt.Fprintln(os.Stderr, "波特率必须大于 0")
		os.Exit(2)
	}

	ui := NewUI()
	if err := ui.Run(*port, *baud); err != nil {
		fmt.Fprintf(os.Stderr, "程序运行失败：%v\n", err)
		os.Exit(1)
	}
}
