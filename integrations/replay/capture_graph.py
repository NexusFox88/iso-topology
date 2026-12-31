"""A trusted example application. The report never imports this module."""
import json
import sys
from datetime import datetime, timezone
from typing import TypedDict

from langgraph.graph import StateGraph, START, END
from langgraph.types import RetryPolicy


class State(TypedDict, total=False):
    round: int
    prior: dict
    first: dict
    stock: dict
    terms: dict


def capture(retry):
    log = []
    attempts = {}

    def record(node, cycle, parents, status="ok"):
        task = f"{node}-{cycle}"
        attempts[task] = attempts.get(task, 0) + 1
        ref = dict(task=task, attempt=attempts[task])
        log.append(dict(**ref, run="quote", namespace="market", node=node,
                        at=datetime.now(timezone.utc).isoformat(), status=status,
                        parents=parents, entry=not parents))
        return ref

    def quote(s):
        cycle = s["round"] + 1
        parents = [s["prior"]] if "prior" in s else []
        return {"round": cycle, "first": record("quote", cycle, parents)}

    def stock(s):
        fail = retry and "stock-1" not in attempts
        result = record("stock", s["round"], [s["first"]], "failed" if fail else "ok")
        if fail:
            raise TimeoutError("Try again")
        return {"stock": result}

    def terms(s):
        return {"terms": record("terms", s["round"], [s["first"]])}

    def settle(s):
        return {"prior": record("settle", s["round"], [s["stock"], s["terms"]])}

    g = StateGraph(State)
    for fn in (quote, terms, settle):
        g.add_node(fn)
    g.add_node(stock, retry_policy=RetryPolicy(max_attempts=2, initial_interval=.01,
                                               jitter=False, retry_on=TimeoutError))
    g.add_edge(START, "quote")
    for branch in ("stock", "terms"):
        g.add_edge("quote", branch)
    g.add_edge(["stock", "terms"], "settle")
    g.add_conditional_edges("settle", lambda s: END if s["round"] == 2 else "quote", [END, "quote"])
    app = g.compile()
    model = app.get_graph()
    app.invoke({"round": 0})
    return dict(tasks=log, nodes=[n for n in model.nodes if n not in (START, END)],
                edges=[[e.source, e.target] for e in model.edges if e.source != START and e.target != END])


if __name__ == "__main__":
    print(json.dumps(capture("--retry" in sys.argv), indent=2))
