package main

import (
	_ "embed"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

//go:embed sketchfab-ripper.user.js
var ripperScript string

func main() {
	format := flag.String("format", "glb", "Export format: glb or fbx")
	outDir := flag.String("out", ".", "Output directory for the downloaded .zip")
	headless := flag.Bool("headless", true, "Run browser in headless mode")
	timeout := flag.Duration("timeout", 2*time.Minute, "Max wait time for model load and export")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] <sketchfab-url>\n", os.Args[0])
		flag.PrintDefaults()
		os.Exit(1)
	}

	targetURL := flag.Arg(0)
	exportFormat := strings.ToUpper(strings.TrimSpace(*format))
	if exportFormat != "GLB" && exportFormat != "FBX" {
		log.Fatalf("invalid format %q: must be glb or fbx", *format)
	}

	absOutDir, err := filepath.Abs(*outDir)
	if err != nil {
		log.Fatalf("resolve output dir: %v", err)
	}
	if err := os.MkdirAll(absOutDir, 0o755); err != nil {
		log.Fatalf("create output dir: %v", err)
	}

	l := launcher.New().
		Headless(*headless).
		Set("disable-background-timer-throttling").
		Set("disable-renderer-backgrounding")

	controlURL, err := l.Launch()
	if err != nil {
		log.Fatalf("launch browser: %v", err)
	}

	browser := rod.New().ControlURL(controlURL).MustConnect()
	defer browser.MustClose()

	// Configure browser to save downloads directly to absOutDir.
	err = proto.BrowserSetDownloadBehavior{
		Behavior:      proto.BrowserSetDownloadBehaviorBehaviorAllow,
		DownloadPath:  absOutDir,
		EventsEnabled: true,
	}.Call(browser)
	if err != nil {
		log.Fatalf("set download behavior: %v", err)
	}

	page := browser.MustPage("")
	page = page.Timeout(*timeout)

	// Listen for download completion before navigating.
	downloadDone := make(chan string, 1)
	var suggestedName string
	go browser.EachEvent(func(e *proto.BrowserDownloadWillBegin) {
		suggestedName = e.SuggestedFilename
		log.Printf("Download started: %s", suggestedName)
	}, func(e *proto.BrowserDownloadProgress) bool {
		if e.State == proto.BrowserDownloadProgressStateCompleted {
			downloadDone <- filepath.Join(absOutDir, suggestedName)
			return true
		}
		return false
	})()

	// Inject unsafeWindow shim and the userscript before any page scripts run.
	if _, err := page.EvalOnNewDocument("window.unsafeWindow = window;\n" + ripperScript); err != nil {
		log.Fatalf("inject userscript: %v", err)
	}

	log.Printf("Opening %s ...", targetURL)
	if err := page.Navigate(targetURL); err != nil {
		log.Fatalf("navigate: %v", err)
	}
	page.MustWaitLoad()

	// Ensure JSZip and FileSaver are available in the page context.
	page.MustAddScriptTag("https://cdnjs.cloudflare.com/ajax/libs/jszip/3.1.5/jszip.min.js")
	page.MustAddScriptTag("https://cdnjs.cloudflare.com/ajax/libs/FileSaver.js/1.3.8/FileSaver.js")

	log.Printf("Waiting for MODEL RIPPER panel and %s button...", exportFormat)
	btnSelector := fmt.Sprintf(`//button[normalize-space(text())="%s" and not(@disabled)]`, exportFormat)
	btn, err := page.ElementX(btnSelector)
	if err != nil {
		log.Fatalf("find %s button: %v", exportFormat, err)
	}

	log.Printf("Triggering %s export...", exportFormat)
	if err := btn.Click(proto.InputMouseButtonLeft, 1); err != nil {
		log.Fatalf("click %s button: %v", exportFormat, err)
	}

	select {
	case savedPath := <-downloadDone:
		fmt.Printf("Saved: %s\n", savedPath)
	case <-time.After(*timeout):
		log.Fatalf("timed out waiting for download to complete")
	}
}
