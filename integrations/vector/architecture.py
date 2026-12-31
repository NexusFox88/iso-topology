"""Produce DOT from the trusted example. Run dot separately for an SVG."""
from diagrams import Diagram, Edge, Node, setdiagram

diagram = Diagram("Settlement", show=False, graph_attr={"splines": "spline", "rankdir": "LR", "pad": "0.35", "ranksep": "2.2", "margin": "0.1"})
setdiagram(diagram)
try:
    orders = Node("Orders", nodeid="orders", shape="box", width="1.5", height="0.85", style="filled", fillcolor="#e6f6f5", labelloc="c")
    bank = Node("Gateway", nodeid="bank", shape="box", width="1.5", height="0.85", style="filled", fillcolor="#e6f6f5", labelloc="c")
    orders >> Edge(id="charge", tailport="ne", headport="nw", color="#173f61", label="authorize") >> bank
    orders >> Edge(id="hold", color="#90580a", label="reserve") >> bank
    bank >> Edge(id="receipt",tailport="sw", headport="se", color="#7451a4", label="confirm") >> orders
    print(diagram.dot.source)
finally:
    setdiagram(None)
