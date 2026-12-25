"""Run with python -m supervisor.trace from the kit root."""

from replay import run, tool
from datetime import date

events = []


@tool
def lookup_order(order_id: int) -> str:
    """Return delivery date for this fixture order."""
    events.append("Orders → Order DB")
    return {41: "2026-05-01"}[order_id]


@tool
def read_policy(category: str) -> str:
    """Return the return window in days, starting the day after delivery."""
    events.append("Returns → Policy")
    return {"standard": "14", "clearance": "0"}[category]


@tool
def orders(order_id: int) -> str:
    """Find the delivery date of an order by number."""
    events.append("Supervisor → Orders")
    results, msg = run(
        "When was order 41 delivered?",
        [lookup_order],
        [("lookup_order", {"order_id": order_id})],
        "2026-05-01",
    )
    assert results == [msg]
    return msg


@tool
def returns(category: str) -> str:
    """Find the window for a product category. No customer fields needed."""
    events.append("Supervisor → Returns")
    results, msg = run(
        "What is the standard return window?",
        [read_policy],
        [("read_policy", {"category": category})],
        "14",
    )
    assert results == [msg]
    return msg


prompt = "Can I return standard order 41 on May 10, 2026?"
results, reply = run(
    prompt,
    [orders, returns],
    [("orders", {"order_id": 41}), ("returns", {"category": "standard"})],
    "Within window",
)
elapsed = (date(2026, 5, 10) - date.fromisoformat(results[0])).days
assert elapsed == 9 and 0 <= elapsed <= int(results[1])
assert events == [
    "Supervisor → Orders",
    "Orders → Order DB",
    "Supervisor → Returns",
    "Returns → Policy",
]
print(*events, sep="\n")
print(f"{elapsed} days since delivery / {results[1]} days allowed. {reply}.")
try:
    run(prompt, [orders, returns], [("lookup_order", {"order_id": 41})], "unexpected")
except ValueError as err:
    if "Tool outside this role: lookup_order" not in str(err):
        raise
    print("Rejected direct call in fixture:", err)
else:
    raise AssertionError("Unexpected access to a specialist tool")
