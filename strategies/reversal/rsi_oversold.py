import numpy as np
from typing import Optional
from base import BaseStrategy, StrategyMeta, Signal, ParamDef


class RSIOversold(BaseStrategy):
    def meta(self) -> StrategyMeta:
        return StrategyMeta(
            name="rsi_oversold", category="reversal", display_name="RSI 超买超卖",
            params=[
                ParamDef(key="period", label="RSI周期", default=14, min_val=5, max_val=30, step=1),
                ParamDef(key="oversold", label="超卖阈值", default=30, min_val=15, max_val=40, step=1),
                ParamDef(key="overbought", label="超买阈值", default=70, min_val=60, max_val=85, step=1),
            ],
        )

    def on_quote(self, quote: dict) -> Optional[Signal]:
        return None

    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        if len(bars) < 20:
            return None
        closes = np.array([b.get("cl", b.get("Cl", 0)) for b in bars])
        period = int(self._params.get("period", 14))
        oversold = float(self._params.get("oversold", 30))
        overbought = float(self._params.get("overbought", 70))
        rsi = self._calc_rsi(closes, period)
        rsi_prev, rsi_curr = rsi[-2], rsi[-1]
        symbol = bars[-1].get("c", bars[-1].get("C", ""))
        if rsi_prev <= oversold and rsi_curr > oversold:
            return Signal(strategy="rsi_oversold", symbol=symbol, action="BUY",
                          confidence=round(float(rsi_curr) / 100, 2), price=float(closes[-1]),
                          reason=f"RSI脱离超卖区({rsi_curr:.1f})", indicators={"rsi": round(float(rsi_curr), 2)})
        elif rsi_prev >= overbought and rsi_curr < overbought:
            return Signal(strategy="rsi_oversold", symbol=symbol, action="SELL",
                          confidence=round((100 - float(rsi_curr)) / 100, 2), price=float(closes[-1]),
                          reason=f"RSI脱离超买区({rsi_curr:.1f})", indicators={"rsi": round(float(rsi_curr), 2)})
        return None

    @staticmethod
    def _calc_rsi(closes: np.ndarray, period: int) -> np.ndarray:
        deltas = np.diff(closes)
        gain = np.where(deltas > 0, deltas, 0)
        loss = np.where(deltas < 0, -deltas, 0)
        avg_gain = np.zeros_like(closes)
        avg_loss = np.zeros_like(closes)
        avg_gain[period] = np.mean(gain[:period])
        avg_loss[period] = np.mean(loss[:period])
        for i in range(period + 1, len(closes)):
            avg_gain[i] = (avg_gain[i - 1] * (period - 1) + gain[i - 1]) / period
            avg_loss[i] = (avg_loss[i - 1] * (period - 1) + loss[i - 1]) / period
        rs = np.divide(avg_gain, avg_loss, out=np.zeros_like(avg_gain), where=avg_loss != 0)
        return 100 - (100 / (1 + rs))
