package main

import "context"

// App is the Wails binding facade. Business logic lands in internal/smb (phase 2).
type App struct {
ctx context.Context
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

// Greet is a temporary smoke-test binding; removed when real bindings arrive.
func (a *App) Greet(name string) string { return "SMBLens skeleton: " + name }