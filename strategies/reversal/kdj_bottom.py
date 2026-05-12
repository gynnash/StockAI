import numpy as np
from typing import Optional
from base import BaseStrategy, StrategyMeta, Signal, ParamDef


class KDGBottom(BaseStrategy):
    def meta(self) -> StrategyMeta:
        return StrategyMeta(
            name="kdj_bottom", category="reversal", display_name="KDJ 底部金叉",
            params=[
                ParamDef(key="n", label="N周期", default=9, min_val=5, max_val=20, step=1),
                ParamDef(key="oversold", label="超卖阈值", default=20, min_val=10, max_val=35, step=1),
            ],
        )

    def on_quote(self, quote: dict) -> Optional[Signal]:
        return None

    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        if len(bars) < 20:
            return None
        n = int(self._params.get("n", 9))
        oversold = float(self._params.get("oversold", 20))
        highs = np.array([b.get("h", b.get("H", 0)) for b in bars])
        lows = np.array([b.get("l", b.get("L", 0)) for b in bars])
        closes = np.array([b.get("cl", b.get("Cl", 0)) for b in bars])
        k, d, j = self._calc_kdj(highs, lows, closes, n)
        symbol = bars[-1].get("c", bars[-1].get("C", ""))
        if k[-2] <= d[-2] and k[-1] > d[-1] and k[-1] < oversold:
            return Signal(strategy="kdj_bottom", symbol=symbol, action="BUY",
                          confidence=0.7, price=float(closes[-1]),
                          reason=f"KDJ底部金叉(K={k[-1]:.1f})",
                          indicators={"k": round(float(k[-1]), 2), "d": round(float(d[-1]), 2), "j": round(float(j[-1]), 2)})
        return None

    @staticmethod
    def _calc_kdj(highs, lows, closes, n):
        k = np.zeros(len(closes))
        d = np.zeros(len(closes))
        j = np.zeros(len(closes))
        for i in range(n, len(closes)):
            high_n = np.max(highs[i - n + 1:i + 1])
            low_n = np.min(lows[i - n + 1:i + 1])
            rsv = (closes[i] - low_n) / (high_n - low_n + 1e-10) * 100
            k[i] = 2 / 3 * k[i - 1] + 1 / 3 * rsv if k[i - 1] != 0 else 50
            d[i] = 2 / 3 * d[i - 1] + 1 / 3 * k[i] if d[i - 1] != 0 else 50
            j[i] = 3 * k[i] - 2 * d[i]
        return k, d, j
