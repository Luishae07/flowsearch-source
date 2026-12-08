//go:build linux || darwin

package main

import (
	"os"
	"syscall"
	"unsafe"
)

func ioctl(fd uintptr, req uintptr, arg unsafe.Pointer) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg)); e != 0 {
		return e
	}
	return nil
}

// rawMode puts the terminal in raw mode (keys arrive one by one, no echo) and returns the way back.
func rawMode() (restore func(), err error) {
	fd := os.Stdin.Fd()
	var old syscall.Termios
	if err := ioctl(fd, getReq, unsafe.Pointer(&old)); err != nil {
		return nil, err
	}
	t := old
	t.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP | syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	t.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	t.Cflag |= syscall.CS8
	t.Cc[syscall.VMIN] = 1
	t.Cc[syscall.VTIME] = 0
	if err := ioctl(fd, setReq, unsafe.Pointer(&t)); err != nil {
		return nil, err
	}
	return func() { ioctl(fd, setReq, unsafe.Pointer(&old)) }, nil
}

// size is the terminal's width and height in characters.
func size() (w, h int) {
	var ws struct{ Row, Col, X, Y uint16 }
	if ioctl(os.Stdout.Fd(), syscall.TIOCGWINSZ, unsafe.Pointer(&ws)) != nil || ws.Col == 0 {
		return 80, 24
	}
	return int(ws.Col), int(ws.Row)
}
