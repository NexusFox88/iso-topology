"""Serve a staged demo on loopback. Never serve the repository root."""

from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path


class Demo(SimpleHTTPRequestHandler):
    def list_directory(self, path):
        self.send_error(404)


root = Path(__file__).resolve().parent
if not (root / "renderer/editor.js").is_file():
    raise SystemExit("Run the editor build script first, then use the staged serve.py.")

with ThreadingHTTPServer(("127.0.0.1", 0), partial(Demo, directory=root)) as server:
    print(f"http://127.0.0.1:{server.server_port}/", flush=True)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass
