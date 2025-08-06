package main

import (
	"context"
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/danieljoos/wincred"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

// App struct
type App struct {
	ctx        context.Context
	projectDir string
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// OnStartup is called when the app starts up
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	cwd, _ := os.Getwd()
	a.projectDir = cwd
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// OpenFileDialog — cross-platform native file picker
func (a *App) OpenFileDialog() (string, error) {
	result, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select a file",
		Filters: []runtime.FileFilter{
			{DisplayName: "All Files", Pattern: "*"},
			{DisplayName: "Text Files", Pattern: "*.txt"},
			{DisplayName: "LaTeX Files", Pattern: "*.tex"},
			{DisplayName: "PDF Files", Pattern: "*.pdf"},
		},
	})
	if err != nil {
		return "", err
	}
	if result == "" {
		return "", fmt.Errorf("no file selected")
	}
	return result, nil
}

// SaveFileDialog — cross-platform native file save dialog
func (a *App) SaveFileDialog(defaultName string) (string, error) {
	result, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Save file as...",
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{DisplayName: "PDF Files", Pattern: "*.pdf"},
			{DisplayName: "LaTeX Files", Pattern: "*.tex"},
			{DisplayName: "All Files", Pattern: "*"},
		},
	})
	if err != nil {
		return "", err
	}
	if result == "" {
		return "", fmt.Errorf("no save location selected")
	}
	return result, nil
}

// OpenDirectoryDialog — cross-platform native folder picker
func (a *App) OpenDirectoryDialog() (string, error) {
	result, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select a folder",
	})
	if err != nil {
		return "", err
	}
	if result == "" {
		return "", fmt.Errorf("no folder selected")
	}
	return result, nil
}

func (a *App) ReadFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (a *App) SaveFile(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}


// CompileLatex compiles LaTeX into PDF using either bundled TinyTeX or system pdflatex
func (a *App) CompileLatex(latexContent string, projectDir string) ([]byte, string, error) {
	// Create temporary directory for compilation
	tempDir, err := os.MkdirTemp("", "resumeai_compile") // ioutil.TempDir → os.MkdirTemp
	if err != nil {
		return nil, "", err
	}
	defer os.RemoveAll(tempDir)

	// Write LaTeX content to temporary file
	texFile := filepath.Join(tempDir, "main.tex")
	err = os.WriteFile(texFile, []byte(latexContent), 0644) // ioutil.WriteFile → os.WriteFile
	if err != nil {
		return nil, "", err
	}

	// Detect TinyTeX pdflatex
	execPath := "pdflatex"
	tinytexDir := filepath.Join(projectDir, "tinytex", "bin")

	var tinytexBinary = filepath.Join(tinytexDir, "windows", "pdflatex.exe")
	
	if _, err := os.Stat(tinytexBinary); err == nil {
		execPath = tinytexBinary
	}

	// Run command with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, execPath, "-interaction=nonstopmode", "-output-directory", tempDir, texFile)
	output, err := cmd.CombinedOutput()
	logOutput := string(output)

	if err != nil {
		return nil, logOutput, fmt.Errorf("LaTeX compile error: %w", err)
	}

	// Read PDF
	pdfFile := filepath.Join(tempDir, "main.pdf")
	pdfData, err := os.ReadFile(pdfFile) // ioutil.ReadFile → os.ReadFile
	if err != nil {
		return nil, logOutput, err
	}

	return pdfData, logOutput, nil
}

// AI Agent Wrappers
func (a *App) TailorResume(latexContent string, jobDesc string, companyInfo string) (string, error) {
	return latexContent, fmt.Errorf("AI integration not implemented yet")
}

func (a *App) ModifySelection(selectedText string, prompt string) (string, error) {
	return selectedText, fmt.Errorf("AI integration not implemented yet")
}

// API Key Management using Windows Credential Manager
func (a *App) SaveApiKey(apiKey string) error {
	cred := wincred.NewGenericCredential("ResumeAI/GeminiAPIKey")
    cred.CredentialBlob = []byte(apiKey)
    return cred.Write()
}

func (a *App) GetApiKey() (string, error) {
	cred, err := wincred.GetGenericCredential("ResumeAI/GeminiAPIKey")
    if err != nil {
        return "", err
    }
    return string(cred.CredentialBlob), nil
}

// Utility functions
func (a *App) GetAppInfo() map[string]string {
	return map[string]string{
		"name":    "Chameleon",
		"version": "1.0.0",
		"author":  "Veeraja-Veeraesh",
	}
}

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title: "Chameleon - AI-Powered LaTeX Resume Builder",
		Width: 1400,
		Height: 900,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 15, G: 23, B: 42, A: 1},
		OnStartup: app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
