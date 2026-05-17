package akshare

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Client is a lightweight HTTP client for the AKShare Python service.
type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	if baseURL == "" {
		baseURL = "http://localhost:8500"
	}
	baseURL = strings.TrimRight(baseURL, "/")
	return &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// Health checks if the AKShare service is reachable.
func (c *Client) Health() error {
	resp, err := c.http.Get(c.baseURL + "/health")
	if err != nil {
		return fmt.Errorf("akshare service unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("akshare service returned %d", resp.StatusCode)
	}
	return nil
}

// NewsItem represents a single news article.
type NewsItem struct {
	Title  string `json:"title"`
	Source string `json:"source"`
	Time   string `json:"time"`
	URL    string `json:"url"`
}

// FetchNews retrieves latest news for a stock (e.g., "SH:600519").
func (c *Client) FetchNews(symbol string) ([]NewsItem, error) {
	resp, err := c.http.Get(c.baseURL + "/news/" + symbol)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result struct {
		News []NewsItem `json:"news"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if result.News == nil {
		result.News = []NewsItem{}
	}
	return result.News, nil
}

// FetchAnnouncements retrieves latest announcements.
func (c *Client) FetchAnnouncements(symbol string) ([]map[string]any, error) {
	resp, err := c.http.Get(c.baseURL + "/announcements/" + symbol)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result struct {
		Announcements []map[string]any `json:"announcements"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if result.Announcements == nil {
		result.Announcements = []map[string]any{}
	}
	return result.Announcements, nil
}

// ResearchItem represents a research report summary.
type ResearchItem struct {
	Title  string `json:"title"`
	Org    string `json:"org"`
	Date   string `json:"date"`
	Rating string `json:"rating"`
}

// FetchResearch retrieves latest research reports.
func (c *Client) FetchResearch(symbol string) ([]ResearchItem, error) {
	resp, err := c.http.Get(c.baseURL + "/research/" + symbol)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result struct {
		Research []ResearchItem `json:"research"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if result.Research == nil {
		result.Research = []ResearchItem{}
	}
	return result.Research, nil
}
