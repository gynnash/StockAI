#!/usr/bin/env python3
"""JSON-RPC 2.0 server for strategy processes. Reads from stdin, writes to stdout."""
import sys
import json
import traceback
from typing import Optional

from base import BaseStrategy, Signal
from trend.macd_cross import MACDCross
from trend.ma_breakout import MABreakout
from trend.bollinger_break import BollingerBreak
from reversal.rsi_oversold import RSIOversold
from reversal.kdj_bottom import KDGBottom
from reversal.bollinger_revert import BollingerRevert
from multifactor.value_factor import ValueFactor
from multifactor.growth_factor import GrowthFactor
from multifactor.momentum_factor import MomentumFactor
from multifactor.quality_factor import QualityFactor
from pattern.head_shoulders import HeadShoulders
from pattern.double_top_bottom import DoubleTopBottom
from pattern.triangle import Triangle


def load_strategies(category: str) -> list[BaseStrategy]:
    registry = {
        "trend": [MACDCross(), MABreakout(), BollingerBreak()],
        "reversal": [RSIOversold(), KDGBottom(), BollingerRevert()],
        "multifactor": [ValueFactor(), GrowthFactor(), MomentumFactor(), QualityFactor()],
        "pattern": [HeadShoulders(), DoubleTopBottom(), Triangle()],
    }
    return registry.get(category, [])


def send_signal(sig: Signal):
    msg = json.dumps({
        "jsonrpc": "2.0",
        "method": "signal",
        "params": {
            "strategy": sig.strategy,
            "symbol": sig.symbol,
            "name": sig.name,
            "action": sig.action,
            "confidence": sig.confidence,
            "price": sig.price,
            "reason": sig.reason,
            "indicators": sig.indicators,
        }
    }, ensure_ascii=False)
    sys.stdout.write(msg + "\n")
    sys.stdout.flush()


def send_result(id_val, result):
    msg = json.dumps({"jsonrpc": "2.0", "result": result, "id": id_val}, ensure_ascii=False)
    sys.stdout.write(msg + "\n")
    sys.stdout.flush()


def send_error(id_val, code, message):
    msg = json.dumps({"jsonrpc": "2.0", "error": {"code": code, "message": message}, "id": id_val}, ensure_ascii=False)
    sys.stdout.write(msg + "\n")
    sys.stdout.flush()


def main():
    category = sys.argv[1] if len(sys.argv) > 1 else "trend"
    strategies = load_strategies(category)
    strategy_map = {s.meta().name: s for s in strategies}

    while True:
        line = sys.stdin.readline()
        if not line:
            break

        try:
            req = json.loads(line.strip())
        except json.JSONDecodeError:
            continue

        method = req.get("method", "")
        req_id = req.get("id")
        params = req.get("params", {})

        try:
            if method == "on_quote":
                for s in strategies:
                    sig = s.on_quote(params)
                    if sig:
                        send_signal(sig)

            elif method == "on_bars":
                for s in strategies:
                    sig = s.on_bars(params)
                    if sig:
                        send_signal(sig)

            elif method == "set_params":
                strategy_name = params.get("strategy", "")
                new_params = params.get("params", {})
                if strategy_name in strategy_map:
                    strategy_map[strategy_name].set_params(new_params)
                if req_id is not None:
                    send_result(req_id, {"ok": True})

            elif method == "run_screening":
                symbols = params.get("symbols", [])
                factors = params.get("factors", [])
                rankings = []
                for s in strategies:
                    if hasattr(s, "score_batch"):
                        rankings = s.score_batch(symbols, factors)
                if req_id is not None:
                    send_result(req_id, {"rankings": rankings})

            elif method == "get_status":
                if req_id is not None:
                    status = [{"name": s.meta().name, "displayName": s.meta().display_name,
                               "category": s.meta().category} for s in strategies]
                    send_result(req_id, {"strategies": status})

            elif method == "ping":
                if req_id is not None:
                    send_result(req_id, {"pong": True})

        except Exception as e:
            if req_id is not None:
                send_error(req_id, -1, str(e))
            traceback.print_exc(file=sys.stderr)


if __name__ == "__main__":
    main()
