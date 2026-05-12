package datasource

import (
	"sync"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/qos"
)

type QOSClient struct {
	client  *qos.QosClient
	onQuote func(Quote)
	mu      sync.Mutex
}

func NewQOSClient(wsURL string) *QOSClient {
	c := qos.NewClient(wsURL)
	qc := &QOSClient{client: c}
	c.OnQuote = func(q qos.Quote) {
		qc.mu.Lock()
		cb := qc.onQuote
		qc.mu.Unlock()
		if cb != nil {
			cb(Quote{
				Code: q.Code, Price: q.Price, YP: q.YP,
				Open: q.Open, High: q.High, Low: q.Low,
				Volume: q.Volume, Turnover: q.Turnover,
				Timestamp: q.Timestamp, Status: q.Status,
			})
		}
	}
	return qc
}

func (c *QOSClient) Name() string                    { return "qos" }
func (c *QOSClient) Connect() error                   { go c.client.Connect(); return nil }
func (c *QOSClient) Subscribe(symbols []string) error { c.client.Subscribe(symbols); return nil }
func (c *QOSClient) OnQuote(fn func(Quote))           { c.mu.Lock(); c.onQuote = fn; c.mu.Unlock() }
func (c *QOSClient) Close() error                     { c.client.Close(); return nil }

type QOSKline struct{ client *qos.QosClient }

func NewQOSKline(wsURL string) *QOSKline { return &QOSKline{qos.NewClient(wsURL)} }
func (k *QOSKline) Name() string         { return "qos" }
func (k *QOSKline) Fetch(symbol, interval string, count int) ([]model.KlineBar, error) {
	// FetchHistoryKline on qos.QosClient returns []json.RawMessage, not []model.KlineBar.
	// A proper adapter should be implemented when kline fetching is needed.
	return nil, nil
}
