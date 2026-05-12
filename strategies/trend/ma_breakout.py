import numpy as np
from typing import Optional
from base import BaseStrategy, StrategyMeta, Signal, ParamDef


class MABreakout(BaseStrategy):
    def meta(self) -> StrategyMeta:
        return StrategyMeta(
            name="ma_breakout", category="trend", display_name="均线突破",
            params=[ParamDef(key="ma_period", label="均线周期", default=20, min_val=5, max_val=120, step=1)],
        )

    def on_quote(self, quote: dict) -> Optional[Signal]:
        return None

    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        if len(bars) < 25:
            return None
        closes = np.array([b.get("cl", b.get("Cl", 0)) for b in bars])
        period = int(self._params.get("ma_period", 20))
        ma = np.mean(closes[-period:])
        symbol = bars[-1].get("c", bars[-1].get("C", ""))
        if closes[-2] <= ma and closes[-1] > ma:
            return Signal(strategy="ma_breakout", symbol=symbol, action="BUY",
                          confidence=0.55, price=float(closes[-1]),
                          reason=f"价格突破MA{period}", indicators={"ma": round(float(ma), 2)})
        elif closes[-2] >= ma and closes[-1] < ma:
            return Signal(strategy="ma_breakout", symbol=symbol, action="SELL",
                          confidence=0.55, price=float(closes[-1]),
                          reason=f"价格跌破MA{period}", indicators={"ma": round(float(ma), 2)})
        return None
