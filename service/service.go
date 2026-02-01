package service

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"golang.org/x/net/html"
)

type ParserService struct {
	chromePath string
}

type JobItem struct {
	Number     int
	Title      string
	DatePosted string
	Link       string
}

type ParseResult struct {
	HTML        string
	TextContent string
	PageTitle   string
	PageURL     string
	Jobs        []JobItem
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

	err := chromedp.Run(ctx,
		chromedp.Navigate(searchURL),
		chromedp.Sleep(20*time.Second),
		chromedp.Title(&pageTitle),
		chromedp.Location(&pageURL),
		chromedp.OuterHTML("html", &html),
		chromedp.Evaluate(`document.body.innerText`, &textContent),
	)

	if err != nil {
		return nil, fmt.Errorf("failed to parse page: %w", err)
	}

	jobs := parseJobItems(html)

	return &ParseResult{
		HTML:        html,
		TextContent: textContent,
		PageTitle:   pageTitle,
		PageURL:     pageURL,
		Jobs:        jobs,
	}, nil
}

func parseJobItems(htmlContent string) []JobItem {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return []JobItem{}
	}

	var jobs []JobItem
	jobNumber := 1

	var findJobElements func(*html.Node)
	findJobElements = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "article" {
			if hasClass(n, "job-result") || hasClass(n, "ergebnis-row") {
				job := extractJobItem(n, jobNumber)
				if job.Title != "" {
					jobs = append(jobs, job)
					jobNumber++
				}
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			findJobElements(c)
		}
	}

	findJobElements(doc)

	if len(jobs) == 0 {
		jobs = parseJobsFromText(htmlContent)
	}

	return jobs
}

func extractJobItem(n *html.Node, number int) JobItem {
	job := JobItem{Number: number}

	var findData func(*html.Node)
	findData = func(node *html.Node) {
		if node.Type == html.ElementNode {
			if node.Data == "h3" || node.Data == "h4" || hasClass(node, "job-title") {
				if job.Title == "" {
					job.Title = getTextContent(node)
				}
			}

			if node.Data == "a" && job.Link == "" {
				for _, attr := range node.Attributes {
					if attr.Key == "href" {
						href := attr.Val
						if strings.Contains(href, "/jobsuche/") || strings.Contains(href, "jobId") {
							if !strings.HasPrefix(href, "http") {
								href = "https://www.arbeitsagentur.de" + href
							}
							job.Link = href
						}
					}
				}
			}

			if hasClass(node, "date") || hasClass(node, "publication-date") || hasClass(node, "job-date") {
				if job.DatePosted == "" {
					job.DatePosted = strings.TrimSpace(getTextContent(node))
				}
			}
		}

		for c := node.FirstChild; c != nil; c = c.NextSibling {
			findData(c)
		}
	}

	findData(n)

	if job.DatePosted == "" {
		job.DatePosted = extractDateFromText(getTextContent(n))
	}

	return job
}

func parseJobsFromText(htmlContent string) []JobItem {
	var jobs []JobItem

	titleRegex := regexp.MustCompile(`<h[234][^>]*>(.*?)</h[234]>`)
	dateRegex := regexp.MustCompile(`(\d{1,2}\.\s*\w+\s*\d{4}|\d{1,2}\.\d{1,2}\.\d{4}|vor\s+\d+\s+\w+)`)
	linkRegex := regexp.MustCompile(`href="(/jobsuche/[^"]+|[^"]*jobId[^"]*)"`)

	titles := titleRegex.FindAllStringSubmatch(htmlContent, -1)
	links := linkRegex.FindAllStringSubmatch(htmlContent, -1)

	for i, titleMatch := range titles {
		if len(titleMatch) > 1 {
			title := cleanHTMLTags(titleMatch[1])
			if title != "" && !isNavigationText(title) {
				job := JobItem{
					Number: i + 1,
					Title:  title,
				}

				if i < len(links) {
					href := links[i][1]
					if !strings.HasPrefix(href, "http") {
						href = "https://www.arbeitsagentur.de" + href
					}
					job.Link = href
				}

				dateMatches := dateRegex.FindStringSubmatch(titleMatch[0] + getContextAround(htmlContent, titleMatch[0]))
				if len(dateMatches) > 0 {
					job.DatePosted = dateMatches[0]
				}

				jobs = append(jobs, job)
			}
		}
	}

	return jobs
}

func hasClass(n *html.Node, className string) bool {
	for _, attr := range n.Attr {
		if attr.Key == "class" && strings.Contains(attr.Val, className) {
			return true
		}
	}
	return false
}

func getTextContent(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var result string
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		result += getTextContent(c)
	}
	return strings.TrimSpace(result)
}

func extractDateFromText(text string) string {
	dateRegex := regexp.MustCompile(`(\d{1,2}\.\s*\w+\s*\d{4}|\d{1,2}\.\d{1,2}\.\d{4}|vor\s+\d+\s+\w+)`)
	matches := dateRegex.FindStringSubmatch(text)
	if len(matches) > 0 {
		return matches[0]
	}
	return ""
}

func cleanHTMLTags(s string) string {
	tagRegex := regexp.MustCompile(`<[^>]*>`)
	s = tagRegex.ReplaceAllString(s, "")
	s = strings.TrimSpace(s)
	return s
}

func isNavigationText(s string) bool {
	nav := []string{"zurück", "weiter", "filter", "suche", "ergebnisse", "seite"}
	lower := strings.ToLower(s)
	for _, n := range nav {
		if strings.Contains(lower, n) && len(s) < 30 {
			return true
		}
	}
	return false
}

func getContextAround(content, match string) string {
	idx := strings.Index(content, match)
	if idx == -1 {
		return ""
	}
	start := idx
	if start > 200 {
		start = idx - 200
	} else {
		start = 0
	}
	end := idx + len(match) + 200
	if end > len(content) {
		end = len(content)
	}
	return content[start:end]
}
