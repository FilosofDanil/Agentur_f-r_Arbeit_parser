package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/chromedp/chromedp"
)

func main() {
	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Println("║     Arbeitsagentur Page Parser                           ║")
	fmt.Println("╚══════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Try to find Chrome or Edge on Windows
	chromePaths := []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		os.Getenv("LOCALAPPDATA") + `\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
	}

	var chromePath string
	for _, path := range chromePaths {
		if _, err := os.Stat(path); err == nil {
			chromePath = path
			break
		}
	}

	if chromePath == "" {
		fmt.Println("❌ Chrome or Edge not found")
		os.Exit(1)
	}

	fmt.Printf("Found browser at: %s\n", chromePath)

	opts := []chromedp.ExecAllocatorOption{
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.ExecPath(chromePath),
		chromedp.Flag("headless", false), // Run with visible browser for debugging
		chromedp.Flag("disable-gpu", false),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
		chromedp.WindowSize(1920, 1080),
	}

	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer allocCancel()

	ctx, cancel := chromedp.NewContext(allocCtx, chromedp.WithLogf(func(string, ...interface{}) {}))
	defer cancel()

	searchURL := "https://www.arbeitsagentur.de/jobsuche/suche?angebotsart=1&was=Java&arbeitsort=Berlin;Magdeburg&veroeffentlichtseit=0"
	fmt.Printf("Opening: %s\n\n", searchURL)
	fmt.Println("⏳ Browser will open visibly - watch what happens...")
	fmt.Println("⏳ This will take about 30 seconds...")

	var html, textContent string
	var pageTitle, pageURL string
	var buf []byte

	err := chromedp.Run(ctx,
		chromedp.Navigate(searchURL),
		chromedp.Sleep(20*time.Second), // Wait for page to fully load
		chromedp.Title(&pageTitle),
		chromedp.Location(&pageURL),
		chromedp.OuterHTML("html", &html),
		chromedp.Evaluate(`document.body.innerText`, &textContent),
		chromedp.CaptureScreenshot(&buf),
	)

	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		fmt.Println("\n⚠️  The browser window should still be open. Check what page loaded.")
		fmt.Println("Press Enter to close...")
		fmt.Scanln()
		os.Exit(1)
	}

	// Save all files
	os.WriteFile("page_source.html", []byte(html), 0644)
	os.WriteFile("page_content.txt", []byte(textContent), 0644)
	os.WriteFile("page_screenshot.png", buf, 0644)

	fmt.Printf("✅ Page title: %s\n", pageTitle)
	fmt.Printf("✅ Page URL: %s\n\n", pageURL)
	fmt.Printf("✅ Saved page_source.html (%d bytes)\n", len(html))
	fmt.Printf("✅ Saved page_content.txt (%d bytes)\n", len(textContent))
	fmt.Println("✅ Saved page_screenshot.png")
	fmt.Println("\n🎉 Done! Check the output files.")
	fmt.Println("\nThe browser will stay open for 10 seconds so you can see the page...")
	time.Sleep(10 * time.Second)
}
