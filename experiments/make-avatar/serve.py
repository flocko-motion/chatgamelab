"""Serves the checkout to this machine only, and takes the viewer's pictures into out/."""
import json
import re
import webbrowser
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
STOCK = ROOT / "frontend/engine/avatar"
PORT = 5178


class Handler(SimpleHTTPRequestHandler):
    extensions_map = {**SimpleHTTPRequestHandler.extensions_map, ".mjs": "text/javascript"}

    def end_headers(self):
        self.send_header("Cache-Control", "no-store")
        super().end_headers()

    def do_GET(self):
        if self.path != "/heads":
            return super().do_GET()
        made = sorted((HERE / "out").glob("*.zip"), key=lambda p: p.stat().st_mtime, reverse=True)
        stock = sorted(STOCK.glob("*.zip"))
        body = json.dumps(["/" + str(p.relative_to(ROOT)) for p in made + stock]).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(body)

    def do_PUT(self):
        name = re.fullmatch(r"/experiments/make-avatar/out/([\w-]+\.png)", self.path)
        # Only the viewer itself may write.
        if not name or self.headers.get("Origin") != f"http://localhost:{PORT}":
            return self.send_error(403)
        (HERE / "out").mkdir(exist_ok=True)
        (HERE / "out" / name[1]).write_bytes(self.rfile.read(int(self.headers["Content-Length"])))
        self.send_response(204)
        self.end_headers()


if __name__ == "__main__":
    url = f"http://localhost:{PORT}/experiments/make-avatar/viewer.html"
    server = ThreadingHTTPServer(("127.0.0.1", PORT), partial(Handler, directory=ROOT))
    print(f"{url}  (Ctrl-C ends it)")
    webbrowser.open(url)
    server.serve_forever()
