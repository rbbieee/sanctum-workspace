package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func noteFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("error getting home directory:", err)
		return ""
	}
	return filepath.Join(home, "sanctum-notes.txt")
}

func (a *App) SaveNote(content string) error {
	path := noteFilePath()
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		fmt.Println("failed saved notes:", err)
		return err
	}
	return nil
}

func (a *App) LoadNote() string {
	path := noteFilePath()
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}
