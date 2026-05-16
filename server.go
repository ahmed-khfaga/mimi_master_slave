// ==========================================
// SERVER (Main Controller)
// ==========================================

package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
)

func main() {

	listener, err := net.Listen("tcp", ":5000")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("[+] Waiting for client connection...")

	conn, err := listener.Accept()
	if err != nil {
		fmt.Println("Connection Error:", err)
		return
	}

	fmt.Println("[+] Client Connected")

	for {

		fmt.Println("\n===== MENU =====")
		fmt.Println("1 - Shutdown Client")
		fmt.Println("2 - Send File")
		fmt.Println("3 - Change Wallpaper")
		fmt.Println("4 - Exit")

		var choice string
		fmt.Print("Enter Choice: ")
		fmt.Scanln(&choice)

		// =========================
		// Shutdown
		// =========================
		if choice == "1" {

			conn.Write([]byte("shutdown\n"))
			fmt.Println("[+] Shutdown command sent")

			// =========================
			// Send File
			// =========================
		} else if choice == "2" {

			var path string

			fmt.Print("Enter file path: ")
			fmt.Scanln(&path)

			file, err := os.Open(path)
			if err != nil {
				fmt.Println("File Error:", err)
				continue
			}

			defer file.Close()

			filename := filepath.Base(path)

			conn.Write([]byte("sendfile:" + filename + "\n"))

			io.Copy(conn, file)

			conn.Write([]byte("<END>"))

			fmt.Println("[+] File sent successfully")

			// =========================
			// Change Wallpaper
			// =========================
		} else if choice == "3" {

			var path string

			fmt.Print("Enter image path: ")
			fmt.Scanln(&path)

			file, err := os.Open(path)
			if err != nil {
				fmt.Println("Image Error:", err)
				continue
			}

			defer file.Close()

			filename := filepath.Base(path)

			fileInfo, _ := file.Stat()
			fileSize := fileInfo.Size()

			conn.Write([]byte(fmt.Sprintf("wallpaper:%s:%d\n", filename, fileSize)))

			io.Copy(conn, file)

			fmt.Println("[+] Wallpaper sent")

		} else if choice == "4" {

			conn.Write([]byte("exit\n"))
			break
		}
	}

	conn.Close()
}
