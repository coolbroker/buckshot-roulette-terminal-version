package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	menuDisplaySpeed    time.Duration = 50 * time.Millisecond
	gameLogDisplaySpeed time.Duration = 1500 * time.Millisecond
	surpriseSpeed       time.Duration = 1000 * time.Millisecond
	dealerTurn          time.Duration = 1500 * time.Millisecond
)

func intInput() (int, error) {
	inputReader := bufio.NewReader(os.Stdin)

	inputString, err := inputReader.ReadString('\n')
	if err != nil {
		return 0, err
	}

	cleanInputString := strings.TrimSpace(inputString)

	intInput, err := strconv.Atoi(cleanInputString)
	if err != nil {
		return 0, err
	}

	return intInput, nil
}

func clearConsole() {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}

	cmd.Stdout = os.Stdout
	cmd.Run()
}

func delayDisplay(format string, delay time.Duration, a ...any) {
	time.Sleep(delay)
	fmt.Printf(format, a...)
}
