package main

import (
	"os/exec"
	"syscall"
)

// プロセスにコンソールを割り当てない（CREATE_NO_WINDOW）
const createNoWindow = 0x08000000

// hideWindow は、GUI のアプリから git などのコンソールのプログラムを呼んだときに、黒いウィンドウが開かないようにする
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
