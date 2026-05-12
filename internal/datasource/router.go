package datasource

import (
	"github.com/black-eleven/stock-monitor/internal/config"
	"github.com/black-eleven/stock-monitor/internal/repo"
)

type Router struct {
	quoteSource       QuoteDataSource
	klineSource       KlineDataSource
	fundamentalSource FundamentalDataSource
}

func NewRouter(cfg *config.Config, dsRepo *repo.DatasourceConfigRepo) (*Router, error) {
	configs, err := dsRepo.GetAll()
	if err != nil {
		return nil, err
	}

	r := &Router{}
	if qc, ok := configs["quote"]; ok {
		r.quoteSource = createQuoteSource(qc.Provider, qc.APIKey, qc.Config)
	} else {
		r.quoteSource = createQuoteSource("qos", cfg.QosKey, nil)
	}
	if kc, ok := configs["kline"]; ok {
		r.klineSource = createKlineSource(kc.Provider, kc.APIKey, kc.Config)
	} else {
		r.klineSource = createKlineSource("qos", cfg.QosKey, nil)
	}
	if fc, ok := configs["fundamental"]; ok {
		r.fundamentalSource = createFundamentalSource(fc.Provider, fc.APIKey, fc.Config)
	}
	return r, nil
}

func (r *Router) QuoteSource() QuoteDataSource             { return r.quoteSource }
func (r *Router) KlineSource() KlineDataSource               { return r.klineSource }
func (r *Router) FundamentalSource() FundamentalDataSource   { return r.fundamentalSource }

func createQuoteSource(provider, apiKey string, cfg map[string]any) QuoteDataSource {
	switch provider {
	case "tushare":
		return NewTushareQuote(apiKey, cfg)
	default:
		return NewQOSClient("wss://api.qos.hk/ws?key=" + apiKey)
	}
}

func createKlineSource(provider, apiKey string, cfg map[string]any) KlineDataSource {
	switch provider {
	case "tushare":
		return NewTushareKline(apiKey, cfg)
	case "yahoo":
		return NewYahooKline()
	default:
		return NewQOSKline("wss://api.qos.hk/ws?key=" + apiKey)
	}
}

func createFundamentalSource(provider, apiKey string, cfg map[string]any) FundamentalDataSource {
	switch provider {
	case "tushare":
		return NewTushareFundamental(apiKey, cfg)
	case "eastmoney":
		return NewEastMoney()
	default:
		return nil
	}
}
