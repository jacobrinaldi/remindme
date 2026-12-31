package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gen2brain/beeep"
)

func main() {
	//check args length
	if len(os.Args) < 3 {
		fmt.Println("usage: remindme <reminder> <time (in minutes)>")
		os.Exit(1)
	}

	var reminderTime time.Duration
	fmt.Sscan(os.Args[len(os.Args)-1], &reminderTime)
	reminderTxt := strings.Join(os.Args[1:len(os.Args)-1], " ")

	//set app name
	beeep.AppName = "Remindme"

	//write the reminder in a .txt file in documents
	writeReminder(reminderTxt)
	notify(reminderTime, reminderTxt)
}

func writeReminder(reminderTxt string) {
	//documents function
	directories()
	//write the reminder and save
	err := os.WriteFile("reminder.txt", []byte(reminderTxt), 0600)
	if err != nil {
		log.Fatal(err)
	}
}

func directories() {
	// find documents directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	docsDir := filepath.Join(homeDir, "Documents")
	//change dir to documents
	os.Chdir(docsDir)
}

func notify(reminderTime time.Duration, reminderTxt string) {
	time.Sleep(reminderTime * time.Minute)
	beeep.Alert("reminder", reminderTxt, "")
}
