package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	// package atau library
	// library itu adalah kode yang ditulis oleh orang lain yang kita bisa pakai
	"golang.org/x/term"
)

// list kata untuk diketik
var wordList = []string{
	"go", "code", "game", "type", "fast",
	"hello", "world", "program", "learn", "fun",
	"keyboard", "screen", "terminal", "speed", "test",
	"practice", "skill", "master", "quick", "brown",
	"fox", "jump", "lazy", "dog", "the",
}

// ANSI Escape Codes
const (
	ColorReset  = "\033[0m"
	ColorGray   = "\033[90m"
	ColorGreen  = "\033[32m"
	ColorRed    = "\033[31m"
	ColorYellow = "\033[33m"
	ColorCyan   = "\033[36m"

	ClearScreen = "\033[2J"
	MoveCursor  = "\033[H"
	HideCursor  = "\033[?25l"
	ShowCursor  = "\033[?25h"
)

// print helper untuk raw mode (pakai \r\n)
func printLine(text string) {
	fmt.Print(text + "\r\n")
}

func main() {
	// 1. SETUP GAME
	wordCount := 20
	words := pickRandomWords(wordCount)
	target := strings.Join(words, " ")

	// 2. SETUP TERMINAL
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		fmt.Println("Error: Tidak bisa masuk raw mode")
		fmt.Println(err)
		return
	}

	defer term.Restore(int(os.Stdin.Fd()), oldState)

	// Sembunyikan kursor untuk tampilan lebih bersih
	fmt.Print(HideCursor)
	defer fmt.Print(ShowCursor)

	// 3. GAME STATE
	// seluruh kata yang sudah diketik
	typed := ""

	// kata yang benar
	correct := 0

	// kata yang salah
	incorrect := 0

	// setup timer
	startTime := time.Time{}
	started := false

	// wadah untuk huruf yang diketik
	buf := make([]byte, 1)
	// int8 int16 int32 int64 uint8 uint16 uint32 uint64 float32 float64

	// 4. GAME LOOP
	for {
		render(target, typed)

		_, err := os.Stdin.Read(buf)
		if err != nil {
			fmt.Println("Error: Gagal membaca input")
			fmt.Println(err)
			return
		}

		char := buf[0]

		// Ctrl+C = Keluar
		// SIGINT = Ctrl+C
		// SIGNAL INTERRUPT
		if char == 3 {
			break
		}

		// Backspace
		if char == 127 || char == 8 {
			if len(typed) > 0 {
				typed = typed[:len(typed)-1]
			}
			continue
		}

		// Abaikan non-printable
		if char < 32 || char > 126 {
			continue
		}

		// Start timer
		if !started {
			startTime = time.Now()
			started = true
		}

		// Process input
		typed += string(char)

		// index itu start dari 0
		pos := len(typed) - 1
		if pos < len(target) {
			if typed[pos] == target[pos] {
				correct++
			} else {
				incorrect++
			}
		}

		// Win condition
		if len(typed) >= len(target) {
			break
		}
	}

	// 5. STATISTIK
	elapsed := time.Since(startTime)

	var accuracy float64
	if correct+incorrect > 0 {
		accuracy = float64(correct) / float64(correct+incorrect) * 100
	}

	minutes := elapsed.Minutes()
	var wpm float64
	if minutes > 0 {
		wpm = (float64(len(typed)) / 5.0) / minutes
	}

	showResults(elapsed, wpm, accuracy, correct, incorrect)
}

func pickRandomWords(count int) []string {
	rand.NewSource(time.Now().UnixNano())
	result := make([]string, count)

	for i := range result {
		randomIndex := rand.Intn(len(wordList))
		result[i] = wordList[randomIndex]
	}

	return result
}

func render(target, typed string) {
	// Clear & reset cursor
	fmt.Print(ClearScreen + MoveCursor)

	// Header
	printLine(ColorCyan + "========================================" + ColorReset)
	printLine(ColorCyan + "            TYPING HERO                 " + ColorReset)
	printLine(ColorCyan + "========================================" + ColorReset)
	printLine("")
	printLine("Ketik teks di bawah. Ctrl+C untuk keluar.")
	printLine("")

	// Render target text dengan warna
	var output strings.Builder
	for i, ch := range target {
		if i < len(typed) {
			if typed[i] == byte(ch) {
				output.WriteString(ColorGreen + string(ch) + ColorReset)
			} else {
				output.WriteString(ColorRed + string(ch) + ColorReset)
			}
		} else if i == len(typed) {
			// Karakter saat ini - highlight dengan background
			output.WriteString("\033[43m\033[30m" + string(ch) + ColorReset)
		} else {
			output.WriteString(ColorGray + string(ch) + ColorReset)
		}
	}
	printLine(output.String())

	printLine("")

	// Progress
	progress := float64(len(typed)) / float64(len(target)) * 100
	printLine(fmt.Sprintf("Progress: %.0f%%", progress))
}

func showResults(elapsed time.Duration, wpm, accuracy float64, correct, incorrect int) {
	fmt.Print(ClearScreen + MoveCursor)

	printLine(ColorCyan + "========================================" + ColorReset)
	printLine(ColorCyan + "           GAME SELESAI!                " + ColorReset)
	printLine(ColorCyan + "========================================" + ColorReset)
	printLine("")
	printLine(fmt.Sprintf("  Waktu     : %.1f detik", elapsed.Seconds()))
	printLine(fmt.Sprintf("  WPM       : %.0f", wpm))
	printLine(fmt.Sprintf("  Akurasi   : %.1f%%", accuracy))
	printLine("")
	printLine(fmt.Sprintf("  Benar     : %d karakter", correct))
	printLine(fmt.Sprintf("  Salah     : %d karakter", incorrect))
	printLine("")
	printLine(ColorGray + "Tekan Enter untuk keluar..." + ColorReset)

	buf := make([]byte, 1)
	_, err := os.Stdin.Read(buf)
	if err != nil {
		fmt.Println("Error: Gagal membaca input")
		fmt.Println(err)
		return
	}
}
