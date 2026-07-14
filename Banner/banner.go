package banner

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/fatih/color"
	"golang.org/x/term"
)

func Type(text string, c *color.Color) {
	for _, char := range text {
		c.Printf("%c", char)
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Println()
}
func Clear() {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "cls")
	case "linux", "darwin", "android":
		cmd = exec.Command("clear")
	default:
		fmt.Print("\033[H\033[2J")
		return
	}

	cmd.Stdout = os.Stdout
	_ = cmd.Run()
}

func TerminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 80
	}
	return width
}

func Center(text string, width int) string {
	padding := (width - len(text)) / 2
	if padding < 0 {
		padding = 0
	}
	return strings.Repeat(" ", padding) + text
}

func Loading() {
	c := color.New(color.FgCyan)
	for i := 0; i < 40; i++ {
		fmt.Print("\r") // লাইনের শুরুতে ফিরে যাও
		c.Printf("Loading...%s", strings.Repeat(".", i%3+1))
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Print("\r")
	color.Yellow("Loading....Success!")
	time.Sleep(5 * time.Second)
	fmt.Print("\r")
	Clear()
}

func ShowBanner() {
	Clear()

	frames := []string{"|", "/", "-", "\\"}
	loader := color.New(color.FgCyan, color.Bold)

	for i := 0; i < 25; i++ {
		fmt.Print("\r")
		loader.Printf("Loading... %s", frames[i%len(frames)])
		time.Sleep(100 * time.Millisecond)
	}

	color.Green("\rLoading... Done!      ")
	time.Sleep(time.Second)

	Clear()

	banner := `
██████╗ ██╗   ██╗████████╗███████╗██╗      █████╗ ██████╗
██╔══██╗╚██╗ ██╔╝╚══██╔══╝██╔════╝██║     ██╔══██╗██╔══██╗
██████╔╝ ╚████╔╝    ██║   █████╗  ██║     ███████║██████╔╝
██╔══██╗  ╚██╔╝     ██║   ██╔══╝  ██║     ██╔══██║██╔══██╗
██████╔╝   ██║      ██║   ███████╗███████╗██║  ██║██████╔╝
╚═════╝    ╚═╝      ╚═╝   ╚══════╝╚══════╝╚═╝  ╚═╝╚═════╝
`

	width := TerminalWidth()
	line := strings.Repeat("─", width)

	fmt.Println(line)
	color.New(color.FgHiRed, color.Bold).Println(Center(banner, width))

	color.New(color.FgHiGreen, color.Bold).Println("ByTeLab Security Toolkit v1.0.0")
	fmt.Println()

	color.New(color.FgHiWhite, color.Bold).Println("GitHub   : https://github.com/ByteLab704")
	color.New(color.FgHiCyan, color.Bold).Println("Telegram : https://t.me/+uDscF7BfklQ2YzZl")
	color.New(color.FgHiYellow, color.Bold).Println("YouTube  : https://www.youtube.com/@ByteLab-ai-1")

	fmt.Println(line)
}
