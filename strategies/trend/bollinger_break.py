import numpy as np
from typing import Optional
from base import BaseStrategy, StrategyMeta, Signal, ParamDef


class BollingerBreak(BaseStrategy):
    def meta(self) -> StrategyMeta:
        return StrategyMeta(
            name="bollinger_break", category="trend", display_name="布林带突破",
            params=[
                ParamDef(key="period", label="周期", default=20, min_val=10, max_val=60, step=1),
                ParamDef(key="std_mult", label="标准差倍数", default=2.0, min_val=1.5, max_val=3.0, step=0.5),
            ],
        )

    def on_quote(self, quote: dict) -> Optional[Signal]:
        return None

    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        if len(bars) < 25:
            return None
        closes = np.array([b.get("cl", b.get("Cl", 0)) for b in bars])
        period = int(self._params.get("period", 20))
        std_mult = float(self._params.get("std_mult", 2.0))
        ma = np.mean(closes[-period:])
        std = np.std(closes[-period:])
        upper = ma + std_mult * std
        lower = ma - std_mult * std
        symbol = bars[-1].get("c", bars[-1].get("C", ""))
        if closes[-2] <= upper and closes[-1] > upper:
            return Signal(strategy="bollinger_break", symbol=symbol, action="BUY",
                          confidence=0.65, price=float(closes[-1]),
                          reason="价格突破布林带上轨",
                          indicators={"ma": round(float(ma), 2), "upper": round(float(upper), 2), "lower": round(float(lower), 2)})
        elif closes[-2] >= lower and closes[-1] < lower:
            return Signal(strategy="bollinger_break", symbol=symbol, action="SELL",
                          confidence=0.65, price=float(closes[-1]),
                          reason="价格跌破布林带下轨",
                          indicators={"ma": round(float(ma), 2), "upper": round(float(upper), 2), "lower": round(float(lower), 2)})
        return None
