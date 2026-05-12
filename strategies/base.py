from abc import ABC, abstractmethod
from dataclasses import dataclass, field, asdict
from typing import Optional
import json


@dataclass
class Signal:
    strategy: str
    symbol: str
    name: str = ""
    action: str = "HOLD"
    confidence: float = 0.0
    price: float = 0.0
    reason: str = ""
    indicators: dict = field(default_factory=dict)

    def to_json(self) -> str:
        return json.dumps(asdict(self), ensure_ascii=False)


@dataclass
class ParamDef:
    key: str
    label: str
    type: str = "number"
    default: float = 0.0
    min_val: float = 0.0
    max_val: float = 100.0
    step: float = 1.0


@dataclass
class StrategyMeta:
    name: str
    category: str
    display_name: str
    params: list = field(default_factory=list)


class BaseStrategy(ABC):
    """Base class for all quant strategies."""

    def __init__(self):
        self._params = {}

    @abstractmethod
    def meta(self) -> StrategyMeta:
        ...

    @abstractmethod
    def on_quote(self, quote: dict) -> Optional[Signal]:
        ...

    @abstractmethod
    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        ...

    def set_params(self, params: dict):
        self._params.update(params)
