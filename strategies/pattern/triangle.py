from typing import Optional
from base import BaseStrategy, StrategyMeta, Signal, ParamDef


class Triangle(BaseStrategy):
    def meta(self) -> StrategyMeta:
        return StrategyMeta(name="triangle", category="pattern", display_name="三角形形态",
                            params=[ParamDef(key="min_confidence", label="最低置信度", default=0.6, min_val=0.3, max_val=1.0, step=0.05)])

    def on_quote(self, quote: dict) -> Optional[Signal]:
        return None

    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        return None
