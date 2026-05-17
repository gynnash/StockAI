package handler

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/qos"
	"github.com/gin-gonic/gin"
)

type KlineHandler struct {
	qos *qos.QosClient
}

func NewKlineHandler(qos *qos.QosClient) *KlineHandler {
	return &KlineHandler{qos: qos}
}

func (h *KlineHandler) Register(r *gin.RouterGroup) {
	r.GET("/kline/:symbol", h.getKline)
}

var ktLookup = map[string]int{
	"1m": 1, "5m": 5, "15m": 15, "30m": 30, "60m": 60,
	"1d": 240, "1w": 360, "1M": 480,
}

func (h *KlineHandler) getKline(c *gin.Context) {
	symbol := c.Param("symbol")
	interval := c.DefaultQuery("interval", "1d")
	countStr := c.DefaultQuery("count", "200")

	kt, ok := ktLookup[interval]
	if !ok {
		kt = 240
	}
	count, _ := strconv.Atoi(countStr)
	if count <= 0 {
		count = 200
	}

	raw, err := h.qos.FetchHistoryKlineCached(symbol, kt, count)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}

	items := parseKlineResponse(raw)
	if items == nil {
		items = []model.KlineItem{}
	}
	c.JSON(http.StatusOK, items)
}

// parseKlineResponse converts raw QOS kline data to KlineItem slice.
// QOS format: [{"c":"SH:600519","k":[[ts,o,cl,h,l,v],...]},...]
func parseKlineResponse(raw []json.RawMessage) []model.KlineItem {
	var items []model.KlineItem
	for _, r := range raw {
		var item struct {
			C string    `json:"c"`
			K [][]any   `json:"k"`
		}
		if err := json.Unmarshal(r, &item); err != nil {
			continue
		}
		ki := model.KlineItem{C: item.C}
		for _, k := range item.K {
			if len(k) < 6 {
				continue
			}
			bar := model.KlineBar{
				Ts: toInt64(k[0]),
				O:  toFloat64(k[1]),
				Cl: toFloat64(k[2]),
				H:  toFloat64(k[3]),
				L:  toFloat64(k[4]),
				V:  toFloat64(k[5]),
			}
			ki.K = append(ki.K, bar)
		}
		// QOS returns bars descending; sort ascending
		sort.Slice(ki.K, func(i, j int) bool { return ki.K[i].Ts < ki.K[j].Ts })
		items = append(items, ki)
	}
	return items
}

func toFloat64(v any) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case string:
		var f float64
		json.Unmarshal([]byte(val), &f)
		return f
	case json.Number:
		f, _ := val.Float64()
		return f
	}
	return 0
}

func toInt64(v any) int64 {
	switch val := v.(type) {
	case float64:
		return int64(val)
	case string:
		var f float64
		json.Unmarshal([]byte(val), &f)
		return int64(f)
	case json.Number:
		i, _ := val.Int64()
		return i
	}
	return 0
}
