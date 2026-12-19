import argparse
import json
import sqlite3
import threading
import time
import urllib.parse
from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

from honeypots import start_honeypots


ROOT = Path(__file__).resolve().parent
STATIC = ROOT / "static"


def utc_now():
    return datetime.now(timezone.utc).isoformat()


def db_connect(db_path):
    con = sqlite3.connect(db_path, check_same_thread=False)
    con.row_factory = sqlite3.Row
    con.execute(
        """
        CREATE TABLE IF NOT EXISTS events (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            timestamp TEXT,
            source_ip TEXT,
            protocol TEXT,
            action TEXT,
            details TEXT,
            country TEXT,
            reputation TEXT,
            mitre TEXT,
            risk INTEGER
        )
        """
    )
    con.execute(
        """
        CREATE TABLE IF NOT EXISTS subscribers (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            queue_key TEXT
        )
        """
    )
    return con


class EventStore:
    def __init__(self, db_path):
        self.db_path = db_path
        self.lock = threading.RLock()
        self.db = db_connect(db_path)
        self.listeners = set()
        self.seed_if_empty()

    def seed_if_empty(self):
        with self.lock:
            count = self.db.execute("SELECT COUNT(*) FROM events").fetchone()[0]
            if count:
                return
        now = time.time()
        seeds = [
            ("10.0.0.27", "SSH", "failed_login", "admin:admin123", "United States", "malicious", "T1110", 78),
            ("10.0.0.27", "HTTP", "scan", "GET /admin/config.php", "United States", "malicious", "T1595", 64),
            ("10.0.0.42", "REDIS", "command", "PING", "Netherlands", "unknown", "T1046", 42),
            ("10.0.0.81", "FTP", "anonymous_login", "USER anonymous", "Germany", "suspicious", "T1078", 51),
            ("10.0.0.27", "REDIS", "command", "CONFIG GET *", "United States", "malicious", "T1005", 86),
            ("10.0.0.63", "MYSQL", "login_attempt", "root:password", "Singapore", "suspicious", "T1110", 58),
        ]
        for i, seed in enumerate(seeds):
            timestamp = datetime.fromtimestamp(now - (len(seeds) - i) * 180, timezone.utc).isoformat()
            self.insert(
                {
                    "timestamp": timestamp,
                    "source_ip": seed[0],
                    "protocol": seed[1],
                    "action": seed[2],
                    "details": seed[3],
                    "country": seed[4],
                    "reputation": seed[5],
                    "mitre": seed[6],
                    "risk": seed[7],
                },
                notify=False,
            )

    def insert(self, event, notify=True):
        event.setdefault("timestamp", utc_now())
        event.setdefault("country", "Unknown")
        event.setdefault("reputation", "unknown")
        event.setdefault("mitre", "T1046")
        event.setdefault("risk", 20)
        with self.lock:
            cur = self.db.execute(
                """INSERT INTO events
                (timestamp, source_ip, protocol, action, details, country, reputation, mitre, risk)
                VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)""",
                (
                    event["timestamp"],
                    event["source_ip"],
                    event["protocol"],
                    event["action"],
                    event["details"],
                    event["country"],
                    event["reputation"],
                    event["mitre"],
                    event["risk"],
                ),
            )
            self.db.commit()
            event["id"] = cur.lastrowid
        if notify:
            payload = json.dumps(event)
            for listener in list(self.listeners):
                listener.put(payload)
        return event

    def events(self, limit=100):
        with self.lock:
            rows = self.db.execute(
                "SELECT * FROM events ORDER BY id DESC LIMIT ?", (limit,)
            ).fetchall()
            return [dict(row) for row in rows]

    def stats(self):
        with self.lock:
            total = self.db.execute("SELECT COUNT(*) FROM events").fetchone()[0]
            attackers = self.db.execute(
                "SELECT COUNT(DISTINCT source_ip) FROM events"
            ).fetchone()[0]
            high = self.db.execute(
                "SELECT COUNT(*) FROM events WHERE risk >= 70"
            ).fetchone()[0]
            protocols = self.db.execute(
                "SELECT protocol, COUNT(*) AS count FROM events GROUP BY protocol ORDER BY count DESC"
            ).fetchall()
        return {
            "total_events": total,
            "unique_attackers": attackers,
            "high_risk_incidents": high,
            "protocols": [dict(row) for row in protocols],
        }

    def attackers(self):
        with self.lock:
            rows = self.db.execute(
                """
                SELECT source_ip, COUNT(*) AS event_count, MAX(risk) AS max_risk,
                       GROUP_CONCAT(DISTINCT protocol) AS protocols,
                       MAX(timestamp) AS last_seen
                FROM events GROUP BY source_ip ORDER BY max_risk DESC, event_count DESC
                """
            ).fetchall()
        return [dict(row) for row in rows]


def risk_for(protocol, action, details):
    score = 20
    text = f"{action} {details}".lower()
    if "failed" in text or "login" in text or "auth" in text:
        score += 30
    if "scan" in text or "config" in text or "enumer" in text:
        score += 25
    if "admin" in text or "root" in text:
        score += 15
    if protocol in {"SSH", "REDIS", "MYSQL"}:
        score += 8
    return min(score, 100)


class ApiHandler(BaseHTTPRequestHandler):
    server_version = "HIVE-X/1.0"

    def log_message(self, fmt, *args):
        return

    def send_json(self, status, payload):
        data = json.dumps(payload).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Cache-Control", "no-store")
        self.send_header("Content-Length", str(len(data)))
        self.send_header("Access-Control-Allow-Origin", "*")
        self.end_headers()
        self.wfile.write(data)

    def do_OPTIONS(self):
        self.send_response(204)
        self.send_header("Access-Control-Allow-Origin", "*")
        self.send_header("Access-Control-Allow-Headers", "Content-Type")
        self.send_header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
        self.end_headers()

    def do_HEAD(self):
        parsed = urllib.parse.urlparse(self.path)
        if parsed.path == "/":
            parsed_path = "/index.html"
        else:
            parsed_path = parsed.path
        target = (STATIC / parsed_path.lstrip("/")).resolve()
        if STATIC.resolve() not in target.parents and target != STATIC.resolve():
            self.send_error(403)
            return
        if not target.is_file():
            self.send_error(404)
            return
        self.send_response(200)
        content_types = {
            ".html": "text/html",
            ".css": "text/css",
            ".js": "application/javascript",
            ".json": "application/json",
        }
        self.send_header("Content-Type", content_types.get(target.suffix, "application/octet-stream"))
        self.send_header("Content-Length", str(target.stat().st_size))
        self.end_headers()

    def do_GET(self):
        parsed = urllib.parse.urlparse(self.path)
        if parsed.path == "/api/health":
            self.send_json(200, {"status": "ok", "service": "HIVE-X"})
        elif parsed.path == "/api/events":
            limit = int(urllib.parse.parse_qs(parsed.query).get("limit", ["100"])[0])
            self.send_json(200, {"events": self.server.store.events(limit)})
        elif parsed.path == "/api/stats":
            self.send_json(200, self.server.store.stats())
        elif parsed.path == "/api/attackers":
            self.send_json(200, {"attackers": self.server.store.attackers()})
        elif parsed.path == "/api/stream":
            self.serve_stream()
        else:
            self.serve_static(parsed.path)

    def do_POST(self):
        parsed = urllib.parse.urlparse(self.path)
        if parsed.path != "/api/events":
            self.send_json(404, {"error": "not found"})
            return
        length = int(self.headers.get("Content-Length", "0"))
        try:
            event = json.loads(self.rfile.read(length).decode("utf-8"))
            event["risk"] = risk_for(
                event.get("protocol", ""),
                event.get("action", ""),
                event.get("details", ""),
            )
            event = self.server.store.insert(event)
            self.send_json(201, event)
        except Exception as exc:
            self.send_json(400, {"error": str(exc)})

    def serve_static(self, path):
        if path == "/":
            path = "/index.html"
        target = (STATIC / path.lstrip("/")).resolve()
        if STATIC.resolve() not in target.parents and target != STATIC.resolve():
            self.send_error(403)
            return
        if not target.is_file():
            self.send_error(404)
            return
        content_types = {
            ".html": "text/html",
            ".css": "text/css",
            ".js": "application/javascript",
            ".json": "application/json",
        }
        data = target.read_bytes()
        self.send_response(200)
        self.send_header("Content-Type", content_types.get(target.suffix, "application/octet-stream"))
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def serve_stream(self):
        import queue

        listener = queue.Queue(maxsize=100)
        self.server.store.listeners.add(listener)
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.send_header("Cache-Control", "no-cache")
        self.send_header("Connection", "keep-alive")
        self.end_headers()
        try:
            while True:
                payload = listener.get(timeout=20)
                self.wfile.write(f"data: {payload}\n\n".encode("utf-8"))
                self.wfile.flush()
        except (BrokenPipeError, ConnectionResetError, TimeoutError):
            pass
        finally:
            self.server.store.listeners.discard(listener)


def parse_args():
    parser = argparse.ArgumentParser(description="HIVE-X Windows honeypot platform")
    parser.add_argument("--host", default="0.0.0.0")
    parser.add_argument("--port", type=int, default=8080)
    parser.add_argument("--db", default=str(ROOT / "hivex.db"))
    return parser.parse_args()


def main():
    args = parse_args()
    store = EventStore(args.db)
    httpd = ThreadingHTTPServer((args.host, args.port), ApiHandler)
    httpd.store = store

    start_honeypots(store)

    print(f"HIVE-X dashboard: http://localhost:{args.port}")
    print(f"HIVE-X API:       http://localhost:{args.port}/api/health")
    httpd.serve_forever()


if __name__ == "__main__":
    main()
