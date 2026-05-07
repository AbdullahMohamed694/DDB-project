package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

// ================== FILE SENDING ==================

func sendFile(ip string, filePath string, wg *sync.WaitGroup) {
	defer wg.Done()

	destPath := fmt.Sprintf(`\\%s\Share\%s`, ip, filepath.Base(filePath))

	src, err := os.Open(filePath)
	if err != nil {
		fmt.Println("❌ File open error:", err)
		return
	}
	defer src.Close()

	dst, err := os.Create(destPath)
	if err != nil {
		fmt.Println("❌ Cannot create file on:", ip, err)
		return
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	if err != nil {
		fmt.Println("❌ Copy failed:", ip, err)
		return
	}

	fmt.Println("📤 File sent to:", ip)
}

// ================== SHUTDOWN ==================

func shutdownWindows(ip string, wg *sync.WaitGroup) {
	defer wg.Done()

	cmd := exec.Command("shutdown", "/m", "\\\\"+ip, "/s", "/t", "0", "/f")

	err := cmd.Run()
	if err != nil {
		fmt.Println("❌ Shutdown failed:", ip, err)
		return
	}

	fmt.Println("💣 Shutdown sent to:", ip)
}

// ================== SEND SCRIPT ==================

func sendScript(ip string, filePath string) error {

	dest := fmt.Sprintf(`\\%s\Share\%s`, ip, filepath.Base(filePath))

	src, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

// ================== DEVICE PROCESS ==================

func processDevice(ip string, filePath string, wg *sync.WaitGroup) {
	defer wg.Done()

	err := sendScript(ip, filePath)
	if err != nil {
		fmt.Println("❌ Error:", ip, err)
		return
	}

	fmt.Println("📤 Script sent to:", ip)
}

// ================== MAIN ==================

func main() {

	devices := []string{
		"192.168.1.14",
	}

	filePath := "test.txt" //"Shar\\set_wallpaper.ps1"

	var wg sync.WaitGroup

	for _, ip := range devices {

		 wg.Add(1)
		 
		// go sendFile(ip, filePath, &wg)

		// go shutdownWindows(ip, &wg)

		go processDevice(ip, filePath, &wg)
	}

	wg.Wait()

	fmt.Println("🔥 All operations completed")
}
