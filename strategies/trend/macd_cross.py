import numpy as np
from typing import Optional
from base import BaseStrategy, StrategyMeta, Signal, ParamDef


class MACDCross(BaseStrategy):
    def meta(self) -> StrategyMeta:
        return StrategyMeta(
            name="macd_cross", category="trend", display_name="MACD 金叉/死叉",
            params=[
                ParamDef(key="fast", label="快线周期", default=12, min_val=5, max_val=50, step=1),
                ParamDef(key="slow", label="慢线周期", default=26, min_val=10, max_val=100, step=1),
                ParamDef(key="signal", label="信号线周期", default=9, min_val=2, max_val=30, step=1),
            ],
        )

    def on_quote(self, quote: dict) -> Optional[Signal]:
        return None

    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        if len(bars) < 35:
            return None
        closes = np.array([b.get("cl", b.get("Cl", 0)) for b in bars])
        fast = int(self._params.get("fast", 12))
        slow = int(self._params.get("slow", 26))
        sig_period = int(self._params.get("signal", 9))
        ema_fast = self._ema(closes, fast)
        ema_slow = self._ema(closes, slow)
        dif = ema_fast - ema_slow
        dea = self._ema(dif, sig_period)
        macd_hist = 2 * (dif - dea)

        symbol = bars[-1].get("c", bars[-1].get("C", ""))
        if dif[-2] <= dea[-2] and dif[-1] > dea[-1]:
            confidence = min(0.6 + abs(float(macd_hist[-1])) / max(abs(dif[-20:])) * 0.4, 1.0)
            return Signal(strategy="macd_cross", symbol=symbol, action="BUY",
                          confidence=round(confidence, 2), price=float(closes[-1]),
                          reason="MACD金叉，DIF上穿DEA",
                          indicators={"dif": round(float(dif[-1]), 4), "dea": round(float(dea[-1]), 4), "macd": round(float(macd_hist[-1]), 4)})
        elif dif[-2] >= dea[-2] and dif[-1] < dea[-1]:
            return Signal(strategy="macd_cross", symbol=symbol, action="SELL",
                          confidence=0.6, price=float(closes[-1]),
                          reason="MACD死叉，DIF下穿DEA",
                          indicators={"dif": round(float(dif[-1]), 4), "dea": round(float(dea[-1]), 4), "macd": round(float(macd_hist[-1]), 4)})
        return None

    @staticmethod
    def _ema(data: np.ndarray, period: int) -> np.ndarray:
        alpha = 2 / (period + 1)
        result = np.zeros_like(data)
        result[0] = data[0]
        for i in range(1, len(data)):
            result[i] = alpha * data[i] + (1 - alpha) * result[i - 1]
        return result
