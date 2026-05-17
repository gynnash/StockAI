"""AKShare data microservice for StockAI."""
import akshare as ak
from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from cache import cache

app = FastAPI(title="StockAI AKShare Service")
app.add_middleware(CORSMiddleware, allow_origins=["*"], allow_methods=["GET"])


def to_ak_code(symbol: str) -> str:
    """SH:600519 -> 600519, SZ:000001 -> 000001"""
    if ":" in symbol:
        return symbol.split(":")[1]
    return symbol


@app.get("/health")
def health():
    return {"status": "ok", "service": "akshare"}


@app.get("/news/{symbol}")
def get_news(symbol: str):
    """Get latest news for a stock. Cached 15 min."""
    code = to_ak_code(symbol)
    cache_key = f"news:{code}"
    cached = cache.get(cache_key)
    if cached is not None:
        return cached

    try:
        df = ak.stock_news_em(symbol=code)
        if df is None or df.empty:
            return {"symbol": code, "news": []}
        items = []
        for _, row in df.head(15).iterrows():
            items.append({
                "title": str(row.get("标题", "")),
                "source": str(row.get("来源", "")),
                "time": str(row.get("发布时间", "")),
                "url": str(row.get("url", "")),
            })
        result = {"symbol": code, "news": items, "source": "eastmoney"}
        cache.set(cache_key, result, 900)
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))


@app.get("/announcements/{symbol}")
def get_announcements(symbol: str):
    """Get latest announcements. Cached 30 min."""
    code = to_ak_code(symbol)
    cache_key = f"ann:{code}"
    cached = cache.get(cache_key)
    if cached is not None:
        return cached

    try:
        df = ak.stock_notice_report(symbol=code)
        if df is None or df.empty:
            return {"symbol": code, "announcements": []}
        items = []
        cols = df.columns.tolist()
        for _, row in df.head(10).iterrows():
            item = {}
            for c in cols:
                item[c] = str(row.get(c, ""))
            items.append(item)
        result = {"symbol": code, "announcements": items, "source": "sse/szse"}
        cache.set(cache_key, result, 1800)
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))


@app.get("/research/{symbol}")
def get_research(symbol: str):
    """Get latest research reports. Cached 1 hour."""
    code = to_ak_code(symbol)
    cache_key = f"research:{code}"
    cached = cache.get(cache_key)
    if cached is not None:
        return cached

    try:
        df = ak.stock_research_report_summary(symbol=code)
        if df is None or df.empty:
            return {"symbol": code, "research": []}
        items = []
        for _, row in df.head(10).iterrows():
            items.append({
                "title": str(row.get("标题", "")),
                "org": str(row.get("机构", "")),
                "date": str(row.get("日期", "")),
                "rating": str(row.get("评级", "")),
            })
        result = {"symbol": code, "research": items, "source": "eastmoney"}
        cache.set(cache_key, result, 3600)
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))


if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8500)
