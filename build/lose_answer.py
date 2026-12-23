"""Passes requests on to GitHub, but answers 502 to the one that starts a run. Then prints how long
GitHub takes to list that run."""
import http.server, json, threading, time, urllib.error, urllib.request

API = "https://api.github.com"


def ask(method, path, headers, body=None):
    keep = {k: v for k, v in headers.items() if k.lower() in ("authorization", "accept")}
    try:
        with urllib.request.urlopen(urllib.request.Request(API + path, body, keep, method=method)) as r:
            return r.status, r.read()
    except urllib.error.HTTPError as e:
        return e.code, e.read()


def listed(path, headers, run, since):
    while time.time() - since < 120:
        runs = json.loads(ask("GET", path, headers)[1]).get("workflow_runs", [])
        if any(r["id"] == run for r in runs):
            print(f"listed {time.time() - since:.1f} s after GitHub's answer", flush=True)
            return
        time.sleep(0.5)
    print("not listed in 120 s", flush=True)


class Handler(http.server.BaseHTTPRequestHandler):
    def handle_any(self):
        body = self.rfile.read(int(self.headers.get("Content-Length") or 0)) or None
        status, answer = ask(self.command, self.path, self.headers, body)
        if self.path.endswith("/dispatches"):
            print(f"GitHub answered {status} {answer.decode()}; the job gets 502", flush=True)
            path = self.path.replace("/dispatches", "/runs?event=workflow_dispatch")
            args = (path, self.headers, json.loads(answer).get("workflow_run_id"), time.time())
            threading.Thread(target=listed, args=args, daemon=True).start()
            status, answer = 502, b'{"message":"lost on purpose"}'
        self.send_response(status)
        self.send_header("Content-Length", str(len(answer)))
        self.end_headers()
        self.wfile.write(answer)

    do_GET = do_POST = handle_any

    def log_message(self, *args):
        pass


http.server.ThreadingHTTPServer(("127.0.0.1", 8099), Handler).serve_forever()
