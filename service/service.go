package service

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/chromedp/chromedp"
)

type ParserService struct {
	chromePath string
}

type ParseResult struct {
	HTML        string
	TextContent string
	Screenshot  []byte
	PageTitle   string
	PageURL     string
}

func NewParserService() (*ParserService, error) {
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
		return nil, fmt.Errorf("Chrome or Edge not found")
	}

	return &ParserService{chromePath: chromePath}, nil
}

func (ps *ParserService) ParseJobSearchPage(searchURL string) (*ParseResult, error) {
	opts := []chromedp.ExecAllocatorOption{
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.ExecPath(ps.chromePath),
		chromedp.Flag("headless", false),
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

	var html, textContent string
	var pageTitle, pageURL string
	var buf []byte

	err := chromedp.Run(ctx,
		chromedp.Navigate(searchURL),
		chromedp.Sleep(20*time.Second),
		chromedp.Title(&pageTitle),
		chromedp.Location(&pageURL),
		chromedp.OuterHTML("html", &html),
		chromedp.Evaluate(`document.body.innerText`, &textContent),
		chromedp.CaptureScreenshot(&buf),
	)

	if err != nil {
		return nil, fmt.Errorf("failed to parse page: %w", err)
	}

	return &ParseResult{
		HTML:        html,
		TextContent: textContent,
		Screenshot:  buf,
		PageTitle:   pageTitle,
		PageURL:     pageURL,
	}, nil
}
