package tushare

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const baseURL = "https://api.tushare.pro"

// Client is a Tushare HTTP API client.
type Client struct {
	token   string
	http    *http.Client
	cache   map[string]*cacheEntry
	cacheMu sync.RWMutex
}

type cacheEntry struct {
	data      any
	expiresAt time.Time
}

// TushareRequest is the standard request body.
type TushareRequest struct {
	APIName string         `json:"api_name"`
	Token   string         `json:"token"`
	Params  map[string]any `json:"params,omitempty"`
	Fields  string         `json:"fields,omitempty"`
}

// TushareResponse is the standard response envelope.
type TushareResponse struct {
	Code int           `json:"code"`
	Msg  string        `json:"msg"`
	Data *TushareData  `json:"data"`
}

// TushareData holds fields and items arrays.
type TushareData struct {
	Fields  []string `json:"fields"`
	Items   [][]any  `json:"items"`
	HasMore bool     `json:"has_more"`
}

func NewClient(token string) *Client {
	return &Client{
		token: token,
		http:  &http.Client{Timeout: 15 * time.Second},
		cache: make(map[string]*cacheEntry),
	}
}

func (c *Client) SetToken(token string) {
	c.token = token
}

// Call invokes a Tushare API and returns the parsed response.
func (c *Client) Call(apiName string, params map[string]any, fields string) (*TushareData, error) {
	if c.token == "" {
		return nil, fmt.Errorf("tushare token not configured")
	}

	reqBody := TushareRequest{
		APIName: apiName,
		Token:   c.token,
		Params:  params,
		Fields:  fields,
	}
	body, _ := json.Marshal(reqBody)

	resp, err := c.http.Post(baseURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("tushare request: %w", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	var tresp TushareResponse
	if err := json.Unmarshal(raw, &tresp); err != nil {
		return nil, fmt.Errorf("tushare response: %w", err)
	}
	if tresp.Code != 0 {
		return nil, fmt.Errorf("tushare error: %s", tresp.Msg)
	}
	return tresp.Data, nil
}

// CallCached invokes Call with a TTL cache.
func (c *Client) CallCached(apiName string, params map[string]any, fields string, ttl time.Duration) (*TushareData, error) {
	key := cacheKey(apiName, params, fields)

	c.cacheMu.RLock()
	if e, ok := c.cache[key]; ok && time.Now().Before(e.expiresAt) {
		data := e.data.(*TushareData)
		c.cacheMu.RUnlock()
		return data, nil
	}
	c.cacheMu.RUnlock()

	data, err := c.Call(apiName, params, fields)
	if err != nil {
		return nil, err
	}

	c.cacheMu.Lock()
	c.cache[key] = &cacheEntry{data: data, expiresAt: time.Now().Add(ttl)}
	c.cacheMu.Unlock()
	return data, nil
}

func cacheKey(api string, params map[string]any, fields string) string {
	b, _ := json.Marshal(params)
	return fmt.Sprintf("%s:%s:%s", api, string(b), fields)
}

// MapItem converts a raw item array to a map keyed by field name.
func MapItem(fields []string, item []any) map[string]any {
	m := make(map[string]any, len(fields))
	for i, f := range fields {
		if i < len(item) {
			m[f] = item[i]
		}
	}
	return m
}

// MapItems converts all items to maps.
func MapItems(data *TushareData) []map[string]any {
	if data == nil {
		return nil
	}
	items := make([]map[string]any, len(data.Items))
	for i, item := range data.Items {
		items[i] = MapItem(data.Fields, item)
	}
	return items
}

// ---- Convenience methods for common endpoints ----

// StockBasic fetches stock basic info list.
func (c *Client) StockBasic(market string) (*TushareData, error) {
	params := map[string]any{"exchange": market, "list_status": "L"}
	return c.CallCached("stock_basic", params,
		"ts_code,name,area,industry,market,list_date,is_hs",
		24*time.Hour)
}

// Daily fetches daily market data.
func (c *Client) Daily(tsCode, startDate, endDate string) (*TushareData, error) {
	params := map[string]any{"ts_code": tsCode, "start_date": startDate, "end_date": endDate}
	return c.CallCached("daily", params,
		"ts_code,trade_date,open,high,low,close,vol,amount,pct_chg",
		5*time.Minute)
}

// FinaIndicator fetches financial indicators.
func (c *Client) FinaIndicator(tsCode, startDate, endDate string) (*TushareData, error) {
	params := map[string]any{"ts_code": tsCode, "start_date": startDate, "end_date": endDate}
	return c.CallCached("fina_indicator", params,
		"ts_code,end_date,roe,roa,grossprofit_margin,netprofit_margin,debt_to_assets,current_ratio,eps,bps,cfps,pe_ttm,pb_lf,ps_ttm,total_mv,revenue_yoy,profit_yoy,netprofit_yoy",
		12*time.Hour)
}

// Income fetches income statement.
func (c *Client) Income(tsCode, startDate, endDate string) (*TushareData, error) {
	params := map[string]any{"ts_code": tsCode, "start_date": startDate, "end_date": endDate}
	return c.CallCached("income", params,
		"ts_code,end_date,revenue,total_cogs,n_income,diluted_eps,revenue_less_interest",
		12*time.Hour)
}

// BalanceSheet fetches balance sheet.
func (c *Client) BalanceSheet(tsCode, startDate, endDate string) (*TushareData, error) {
	params := map[string]any{"ts_code": tsCode, "start_date": startDate, "end_date": endDate}
	return c.CallCached("balancesheet", params,
		"ts_code,end_date,total_assets,total_liab,total_hldr_eqy_inc_min_int,current_assets,current_liab",
		12*time.Hour)
}

// CashFlow fetches cash flow statement.
func (c *Client) CashFlow(tsCode, startDate, endDate string) (*TushareData, error) {
	params := map[string]any{"ts_code": tsCode, "start_date": startDate, "end_date": endDate}
	return c.CallCached("cashflow", params,
		"ts_code,end_date,n_cashflow_act,n_cashflow_inv_act,n_cashflow_fin_act,c_fr_sale_sg,c_inf_fr_operate_act",
		12*time.Hour)
}

// Top10Holders fetches top 10 shareholders.
func (c *Client) Top10Holders(tsCode, endDate string) (*TushareData, error) {
	params := map[string]any{"ts_code": tsCode, "end_date": endDate}
	return c.CallCached("top10_holders", params,
		"ts_code,end_date,holder_name,hold_amount,hold_ratio",
		24*time.Hour)
}

// TradeCal fetches trading calendar.
func (c *Client) TradeCal(exchange, startDate, endDate string) (*TushareData, error) {
	params := map[string]any{"exchange": exchange, "start_date": startDate, "end_date": endDate, "is_open": "0"}
	return c.CallCached("trade_cal", params,
		"exchange,cal_date,is_open,pretrade_date",
		24*time.Hour)
}

// StkLimit fetches daily price limits.
func (c *Client) StkLimit(tsCode, startDate, endDate string) (*TushareData, error) {
	params := map[string]any{"ts_code": tsCode, "start_date": startDate, "end_date": endDate}
	return c.CallCached("stk_limit", params,
		"ts_code,trade_date,up_limit,down_limit",
		5*time.Minute)
}
