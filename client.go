package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

const (
	serverIP = "10.227.27.207"
	port     = "5000"
)

func main() {
	conn, err := net.Dial("tcp", serverIP+":"+port)
	if err != nil {
		fmt.Println("Connection error:", err)
		return
	}
	fmt.Println("[+] Connected to server")

	reader := bufio.NewReader(conn)
	for {
		comand, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Disconnected")
			return
		}
		comand = strings.TrimSpace(comand)

		if comand == "shutdown" {
			fmt.Println("[+] Shutdown command reveived")
			exec.Command("sutdown", "/s", "/t", "0").Run()
		} else if strings.HasPrefix(comand, "sendfile:") {
			filename := strings.Split(comand, ":")[1]

			file, err := os.Create(filename)
			if err != nil {
				fmt.Println("File error:", err)
				continue
			}
			buffer := make([]byte, 1024)
			for {
				n, _ := conn.Read(buffer)
				data := buffer[:n]
				if strings.Contains(string(data), "<END>") {
					data = []byte(strings.ReplaceAll(string(data), "<END>", ""))
					file.Write(data)
					break
				}
				file.Write(data)

			}
			file.Close()
			fmt.Println("[+] File reveived", filename)
		} else if strings.HasPrefix(comand, "wallpaper:") {
			filename := strings.Split(comand, ":")[1]
			file, err := os.Create(filename)
			if err != nil {
				fmt.Println("Image Error:", err)
				continue
			}

			buffer := make([]byte, 1024)
			for {
				n, _ := conn.Read(buffer)
				data := buffer[:n]
				if strings.Contains(string(data), "<END>") {
					data = []byte(strings.ReplaceAll(string(data), "<END>", ""))
					file.Write(data)
					break
				}
				file.Write(data)
			}
			file.Close()
			absPath, _ := os.Getwd()
			fullpath := absPath + "//" + filename
			changeWallpaper(fullpath)
			fmt.Println("[+] wallpaper changed")

		} else if comand == "exit" {
			break
		}
	}
	conn.Close()
}
func changeWallpaper(path string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	systemParametersInfo := user32.NewProc("SystemParametersInfoW")

	ptr, _ := syscall.UTF16PtrFromString(path)
	systemParametersInfo.Call(
		uintptr(20),
		uintptr(0),
		uintptr(unsafe.Pointer(ptr)),
		uintptr(3),
	)
}
