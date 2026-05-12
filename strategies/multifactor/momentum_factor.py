from typing import Optional
from base import BaseStrategy, StrategyMeta, Signal, ParamDef


class MomentumFactor(BaseStrategy):
    def meta(self) -> StrategyMeta:
        return StrategyMeta(name="momentum_factor", category="multifactor", display_name="动量因子",
                            params=[ParamDef(key="weight", label="权重", default=0.25, min_val=0, max_val=1, step=0.05)])

    def on_quote(self, quote: dict) -> Optional[Signal]:
        return None

    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        return None

    def score_batch(self, symbols: list[str], factors: list[str]) -> list[dict]:
        return []
