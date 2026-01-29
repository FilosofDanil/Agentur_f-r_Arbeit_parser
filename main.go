package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"os"
	"strings"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

// API Response structures
type JobSearchResponse struct {
	Stellenangebote []Stellenangebot `json:"stellenangebote"`
	MaxErgebnisse   int              `json:"maxErgebnisse"`
	Page            int              `json:"page"`
	Size            int              `json:"size"`
}

type Stellenangebot struct {
	Hashid                 string   `json:"hashId"`
	Beruf                  string   `json:"beruf"`
	Titel                  string   `json:"titel"`
	Refnr                  string   `json:"refnr"`
	Arbeitgeber            string   `json:"arbeitgeber"`
	ArbeitgeberHashId      string   `json:"arbeitgeberHashId"`
	ArbeitgeberLogo        string   `json:"arbeitgeberLogo"`
	Arbeitsort             Ort      `json:"arbeitsort"`
	Eintrittsdatum         string   `json:"eintrittsdatum"`
	Aktualitaet            string   `json:"aktualitaet"`
	ModifikationsTimestamp string   `json:"modifikationsTimestamp"`
	Veroeffentlicht        string   `json:"veroeffentlicht"`
	Befristung             string   `json:"befristung"`
	Externeurl             string   `json:"externeUrl"`
	Angebotsart            string   `json:"angebotsart"`
	Arbeitszeit            string   `json:"arbeitszeit"`
	Arbeitszeitmodelle     []string `json:"arbeitszeitmodelle"`
	Verguetung             string   `json:"verguetung"`
}

type Ort struct {
	Ort         string       `json:"ort"`
	Plz         string       `json:"plz"`
	Region      string       `json:"region"`
	Land        string       `json:"land"`
	Strasse     string       `json:"strasse"`
	Koordinaten *Koordinaten `json:"koordinaten"`
}

type Koordinaten struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// SearchParams holds the search parameters
type SearchParams struct {
	Angebotsart         string
	Was                 string
	Arbeitsort          string
	Veroeffentlichtseit string
}

// BuildURL constructs the search URL
func (p SearchParams) BuildURL() string {
	return fmt.Sprintf(
		"https://www.arbeitsagentur.de/jobsuche/suche?angebotsart=%s&was=%s&arbeitsort=%s&veroeffentlichtseit=%s",
		p.Angebotsart,
		p.Was,
		p.Arbeitsort,
		p.Veroeffentlichtseit,
	)
}

// FetchJobsWithBrowser uses chromedp to fetch jobs by intercepting API responses
func FetchJobsWithBrowser(params SearchParams) (*JobSearchResponse, error) {
	// Create context with timeout
	ctx, cancel := chromedp.NewContext(context.Background(), chromedp.WithLogf(log.Printf))
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	var jobsResponse *JobSearchResponse
	var captureErr error

	// Set up network event listening
	chromedp.ListenTarget(ctx, func(ev interface{}) {
		switch e := ev.(type) {
		case *network.EventResponseReceived:
			if strings.Contains(e.Response.URL, "jobboerse/jobsuche-service") && strings.Contains(e.Response.URL, "/jobs") {
				go func() {
					// Get response body
					bodyCtx := ctx
					var body []byte
					err := chromedp.Run(bodyCtx, chromedp.ActionFunc(func(ctx context.Context) error {
						var err error
						body, err = network.GetResponseBody(e.RequestID).Do(ctx)
						return err
					}))
					if err != nil {
						captureErr = err
						return
					}

					var resp JobSearchResponse
					if err := json.Unmarshal(body, &resp); err != nil {
						captureErr = err
						return
					}
					jobsResponse = &resp
				}()
			}
		}
	})

	searchURL := params.BuildURL()
	fmt.Printf("Opening browser at: %s\n", searchURL)

	// Navigate and wait for page to load
	err := chromedp.Run(ctx,
		network.Enable(),
		chromedp.Navigate(searchURL),
		// Wait for the job results to appear
		chromedp.WaitVisible(`[class*="ergebnisliste"]`, chromedp.ByQuery),
		// Give some extra time for API response
		chromedp.Sleep(3*time.Second),
	)

	if err != nil {
		return nil, fmt.Errorf("chromedp error: %w", err)
	}

	if captureErr != nil {
		return nil, fmt.Errorf("capture error: %w", captureErr)
	}

	if jobsResponse == nil {
		return nil, fmt.Errorf("no job response captured")
	}

	return jobsResponse, nil
}

// GenerateHTML creates an HTML file with the job listings
func GenerateHTML(jobs *JobSearchResponse, params SearchParams, filename string) error {
	htmlTemplate := `<!DOCTYPE html>
<html lang="de">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Arbeitsagentur Jobsuche - {{.SearchTerm}}</title>
    <style>
        @import url('https://fonts.googleapis.com/css2?family=DM+Sans:ital,opsz,wght@0,9..40,100..1000;1,9..40,100..1000&family=Space+Mono:ital,wght@0,400;0,700;1,400;1,700&display=swap');
        
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        :root {
            --primary: #e41e26;
            --primary-dark: #b81920;
            --bg-dark: #0f0f0f;
            --bg-card: #1a1a1a;
            --bg-card-hover: #242424;
            --text-primary: #ffffff;
            --text-secondary: #a0a0a0;
            --text-muted: #666666;
            --accent-green: #22c55e;
            --accent-blue: #3b82f6;
            --accent-amber: #f59e0b;
            --border: #2a2a2a;
        }
        
        body {
            font-family: 'DM Sans', -apple-system, BlinkMacSystemFont, sans-serif;
            background: var(--bg-dark);
            color: var(--text-primary);
            line-height: 1.6;
            min-height: 100vh;
        }
        
        .header {
            background: linear-gradient(135deg, var(--primary) 0%, var(--primary-dark) 100%);
            padding: 3rem 2rem;
            position: relative;
            overflow: hidden;
        }
        
        .header::before {
            content: '';
            position: absolute;
            top: -50%;
            right: -10%;
            width: 400px;
            height: 400px;
            background: rgba(255,255,255,0.1);
            border-radius: 50%;
        }
        
        .header::after {
            content: '';
            position: absolute;
            bottom: -30%;
            left: -5%;
            width: 300px;
            height: 300px;
            background: rgba(0,0,0,0.1);
            border-radius: 50%;
        }
        
        .header-content {
            max-width: 1400px;
            margin: 0 auto;
            position: relative;
            z-index: 1;
        }
        
        .header h1 {
            font-family: 'Space Mono', monospace;
            font-size: 2.5rem;
            font-weight: 700;
            margin-bottom: 0.5rem;
            letter-spacing: -0.02em;
        }
        
        .header-meta {
            font-size: 1rem;
            opacity: 0.9;
        }
        
        .search-info {
            display: flex;
            gap: 1.5rem;
            margin-top: 1.5rem;
            flex-wrap: wrap;
        }
        
        .search-tag {
            background: rgba(255,255,255,0.2);
            padding: 0.5rem 1rem;
            border-radius: 9999px;
            font-size: 0.875rem;
            font-weight: 500;
            backdrop-filter: blur(10px);
        }
        
        .container {
            max-width: 1400px;
            margin: 0 auto;
            padding: 2rem;
        }
        
        .stats-bar {
            display: flex;
            gap: 2rem;
            padding: 1.5rem 0;
            border-bottom: 1px solid var(--border);
            margin-bottom: 2rem;
        }
        
        .stat {
            display: flex;
            flex-direction: column;
        }
        
        .stat-value {
            font-family: 'Space Mono', monospace;
            font-size: 2rem;
            font-weight: 700;
            color: var(--primary);
        }
        
        .stat-label {
            font-size: 0.75rem;
            text-transform: uppercase;
            letter-spacing: 0.1em;
            color: var(--text-muted);
        }
        
        .jobs-grid {
            display: grid;
            gap: 1rem;
        }
        
        .job-card {
            background: var(--bg-card);
            border: 1px solid var(--border);
            border-radius: 12px;
            padding: 1.5rem;
            transition: all 0.2s ease;
            display: grid;
            grid-template-columns: 1fr auto;
            gap: 1rem;
            align-items: start;
        }
        
        .job-card:hover {
            background: var(--bg-card-hover);
            border-color: var(--primary);
            transform: translateY(-2px);
            box-shadow: 0 10px 40px rgba(228, 30, 38, 0.1);
        }
        
        .job-main {
            min-width: 0;
        }
        
        .job-number {
            font-family: 'Space Mono', monospace;
            font-size: 0.75rem;
            color: var(--text-muted);
            margin-bottom: 0.5rem;
        }
        
        .job-title {
            font-size: 1.25rem;
            font-weight: 600;
            margin-bottom: 0.5rem;
            color: var(--text-primary);
            line-height: 1.3;
        }
        
        .job-company {
            font-size: 1rem;
            color: var(--accent-blue);
            font-weight: 500;
            margin-bottom: 1rem;
        }
        
        .job-meta {
            display: flex;
            flex-wrap: wrap;
            gap: 0.75rem;
        }
        
        .job-tag {
            display: inline-flex;
            align-items: center;
            gap: 0.375rem;
            padding: 0.375rem 0.75rem;
            background: rgba(255,255,255,0.05);
            border-radius: 6px;
            font-size: 0.8125rem;
            color: var(--text-secondary);
        }
        
        .job-tag.location {
            color: var(--accent-green);
        }
        
        .job-tag.salary {
            color: var(--accent-amber);
            font-weight: 600;
        }
        
        .job-tag.time {
            color: var(--accent-blue);
        }
        
        .job-actions {
            display: flex;
            flex-direction: column;
            gap: 0.5rem;
            align-items: flex-end;
        }
        
        .job-date {
            font-family: 'Space Mono', monospace;
            font-size: 0.75rem;
            color: var(--text-muted);
            white-space: nowrap;
        }
        
        .job-link {
            display: inline-flex;
            align-items: center;
            gap: 0.5rem;
            padding: 0.5rem 1rem;
            background: var(--primary);
            color: white;
            text-decoration: none;
            border-radius: 8px;
            font-size: 0.875rem;
            font-weight: 500;
            transition: background 0.2s;
        }
        
        .job-link:hover {
            background: var(--primary-dark);
        }
        
        .job-ref {
            font-family: 'Space Mono', monospace;
            font-size: 0.6875rem;
            color: var(--text-muted);
            margin-top: 0.5rem;
        }
        
        .footer {
            text-align: center;
            padding: 3rem 2rem;
            color: var(--text-muted);
            font-size: 0.875rem;
            border-top: 1px solid var(--border);
            margin-top: 2rem;
        }
        
        .footer a {
            color: var(--primary);
            text-decoration: none;
        }
        
        .empty-state {
            text-align: center;
            padding: 4rem 2rem;
            color: var(--text-secondary);
        }
        
        .empty-state h2 {
            font-size: 1.5rem;
            margin-bottom: 1rem;
        }
        
        @media (max-width: 768px) {
            .header {
                padding: 2rem 1rem;
            }
            
            .header h1 {
                font-size: 1.75rem;
            }
            
            .container {
                padding: 1rem;
            }
            
            .job-card {
                grid-template-columns: 1fr;
            }
            
            .job-actions {
                flex-direction: row;
                align-items: center;
                justify-content: space-between;
                width: 100%;
                padding-top: 1rem;
                border-top: 1px solid var(--border);
            }
            
            .stats-bar {
                gap: 1rem;
            }
            
            .stat-value {
                font-size: 1.5rem;
            }
        }
    </style>
</head>
<body>
    <header class="header">
        <div class="header-content">
            <h1>🔍 Jobsuche Arbeitsagentur</h1>
            <p class="header-meta">Stellenangebote der Bundesagentur für Arbeit</p>
            <div class="search-info">
                <span class="search-tag">📋 {{.SearchTerm}}</span>
                <span class="search-tag">📍 {{.Locations}}</span>
                <span class="search-tag">📅 Heute veröffentlicht</span>
            </div>
        </div>
    </header>
    
    <main class="container">
        <div class="stats-bar">
            <div class="stat">
                <span class="stat-value">{{.TotalJobs}}</span>
                <span class="stat-label">Stellenangebote</span>
            </div>
            <div class="stat">
                <span class="stat-value">{{.Timestamp}}</span>
                <span class="stat-label">Stand</span>
            </div>
        </div>
        
        {{if .Jobs}}
        <div class="jobs-grid">
            {{range $index, $job := .Jobs}}
            <article class="job-card">
                <div class="job-main">
                    <div class="job-number">#{{add $index 1}}</div>
                    <h2 class="job-title">{{$job.Titel}}</h2>
                    <div class="job-company">{{if $job.Arbeitgeber}}{{$job.Arbeitgeber}}{{else}}Arbeitgeber nicht angegeben{{end}}</div>
                    <div class="job-meta">
                        {{if $job.Arbeitsort.Ort}}
                        <span class="job-tag location">📍 {{$job.Arbeitsort.Ort}}{{if $job.Arbeitsort.Region}}, {{$job.Arbeitsort.Region}}{{end}}</span>
                        {{end}}
                        {{if $job.Verguetung}}
                        <span class="job-tag salary">💰 {{$job.Verguetung}}</span>
                        {{end}}
                        {{if $job.Arbeitszeit}}
                        <span class="job-tag time">⏱️ {{$job.Arbeitszeit}}</span>
                        {{end}}
                        {{if $job.Befristung}}
                        <span class="job-tag">📝 {{$job.Befristung}}</span>
                        {{end}}
                    </div>
                    <div class="job-ref">Ref: {{$job.Refnr}}</div>
                </div>
                <div class="job-actions">
                    {{if $job.Veroeffentlicht}}
                    <span class="job-date">{{$job.Veroeffentlicht}}</span>
                    {{end}}
                    <a href="https://www.arbeitsagentur.de/jobsuche/jobdetail/{{$job.Hashid}}" target="_blank" class="job-link">
                        Details →
                    </a>
                </div>
            </article>
            {{end}}
        </div>
        {{else}}
        <div class="empty-state">
            <h2>Keine Stellenangebote gefunden</h2>
            <p>Versuchen Sie andere Suchkriterien oder einen anderen Zeitraum.</p>
        </div>
        {{end}}
    </main>
    
    <footer class="footer">
        <p>Datenquelle: <a href="https://www.arbeitsagentur.de" target="_blank">Bundesagentur für Arbeit</a></p>
        <p>Generiert am {{.GeneratedAt}}</p>
    </footer>
</body>
</html>`

	tmpl := template.New("jobs")
	tmpl = tmpl.Funcs(template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
	})

	tmpl, err := tmpl.Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	locations := strings.ReplaceAll(params.Arbeitsort, ";", ", ")

	data := struct {
		Jobs        []Stellenangebot
		TotalJobs   int
		SearchTerm  string
		Locations   string
		Timestamp   string
		GeneratedAt string
	}{
		Jobs:        jobs.Stellenangebote,
		TotalJobs:   jobs.MaxErgebnisse,
		SearchTerm:  params.Was,
		Locations:   locations,
		Timestamp:   time.Now().Format("15:04"),
		GeneratedAt: time.Now().Format("02.01.2006 15:04:05"),
	}

	if err := tmpl.Execute(file, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

func main() {
	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Println("║     Arbeitsagentur Job Parser                            ║")
	fmt.Println("║     Parsing jobs from Bundesagentur für Arbeit           ║")
	fmt.Println("╚══════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Search parameters matching the URL
	params := SearchParams{
		Angebotsart:         "1",
		Was:                 "Java",
		Arbeitsort:          "Berlin;Magdeburg",
		Veroeffentlichtseit: "0",
	}

	fmt.Printf("Search Parameters:\n")
	fmt.Printf("  • Search Term: %s\n", params.Was)
	fmt.Printf("  • Locations: %s\n", params.Arbeitsort)
	fmt.Printf("  • Type: Arbeit (Work)\n")
	fmt.Printf("  • Published: Today\n")
	fmt.Println()

	// Fetch jobs using headless browser
	fmt.Println("⏳ Starting headless browser to fetch jobs...")
	jobs, err := FetchJobsWithBrowser(params)
	if err != nil {
		fmt.Printf("❌ Error fetching jobs: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Found %d jobs (showing %d)\n", jobs.MaxErgebnisse, len(jobs.Stellenangebote))
	fmt.Println()

	// Print job summary
	if len(jobs.Stellenangebote) > 0 {
		fmt.Println("📋 Job Listings Preview:")
		fmt.Println(strings.Repeat("─", 60))

		limit := 5
		if len(jobs.Stellenangebote) < limit {
			limit = len(jobs.Stellenangebote)
		}

		for i, job := range jobs.Stellenangebote[:limit] {
			fmt.Printf("%d. %s\n", i+1, job.Titel)
			if job.Arbeitgeber != "" {
				fmt.Printf("   🏢 %s\n", job.Arbeitgeber)
			}
			if job.Arbeitsort.Ort != "" {
				fmt.Printf("   📍 %s\n", job.Arbeitsort.Ort)
			}
			if job.Verguetung != "" {
				fmt.Printf("   💰 %s\n", job.Verguetung)
			}
			fmt.Println()
		}

		if len(jobs.Stellenangebote) > limit {
			fmt.Printf("   ... and %d more jobs\n", len(jobs.Stellenangebote)-limit)
		}
	}

	// Generate HTML
	outputFile := "jobs.html"
	fmt.Printf("\n📄 Generating HTML file: %s\n", outputFile)

	if err := GenerateHTML(jobs, params, outputFile); err != nil {
		fmt.Printf("❌ Error generating HTML: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Successfully generated %s\n", outputFile)
	fmt.Println("\n🎉 Done! Open the HTML file in your browser to view the results.")
}
