import socket
import threading
from datetime import datetime, timezone


def utc_now():
    return datetime.now(timezone.utc).isoformat()


def score(action, details):
    text = f"{action} {details}".lower()
    risk = 25
    if "login" in text or "user" in text or "auth" in text:
        risk += 30
    if "scan" in text or "config" in text or "enum" in text:
        risk += 25
    if "admin" in text or "root" in text:
        risk += 15
    return min(risk, 100)


class Honeypot:
    def __init__(self, name, port, store):
        self.name = name
        self.port = port
        self.store = store

    def emit(self, client_ip, action, details):
        if client_ip.startswith("127.") or client_ip.startswith("::"):
            client_ip = "WSL-LOCAL"
        protocol_map = {
            "SSH": "SSH",
            "HTTP": "HTTP",
            "FTP": "FTP",
            "SMB": "SMB",
            "MYSQL": "MYSQL",
            "REDIS": "REDIS",
        }
        protocol = protocol_map[self.name]
        self.store.insert(
            {
                "timestamp": utc_now(),
                "source_ip": client_ip,
                "protocol": protocol,
                "action": action,
                "details": details,
                "country": "Lab / WSL",
                "reputation": "controlled",
                "mitre": "T1110" if "login" in action else "T1046",
                "risk": score(action, details),
            }
        )

    def listen(self, handler):
        server = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        server.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        try:
            server.bind(("0.0.0.0", self.port))
        except OSError as exc:
            print(f"[{self.name}] port {self.port} unavailable: {exc}")
            return
        server.listen(20)
        print(f"[{self.name}] listening on 0.0.0.0:{self.port}")
        while True:
            try:
                conn, addr = server.accept()
                threading.Thread(
                    target=handler,
                    args=(conn, addr),
                    daemon=True,
                ).start()
            except OSError:
                break


def start_honeypots(store):
    def start(name, port, handler):
        honeypot = Honeypot(name, port, store)
        threading.Thread(
            target=honeypot.listen,
            args=(handler(honeypot),),
            daemon=True,
        ).start()

    def ssh(h):
        def handler(conn, addr):
            with conn:
                conn.sendall(b"SSH-2.0-OpenSSH_9.6p1 HIVE-X\r\n")
                try:
                    data = conn.recv(4096)
                    text = data.decode("utf-8", "replace").strip()
                    h.emit(addr[0], "connection", text or "banner probe")
                    if text:
                        h.emit(addr[0], "login_attempt", "SSH protocol handshake")
                except socket.timeout:
                    pass
        return handler

    def http(h):
        def handler(conn, addr):
            conn.settimeout(3)
            with conn:
                try:
                    data = conn.recv(4096)
                    request = data.decode("utf-8", "replace").strip()
                    first = request.splitlines()[0] if request else "empty probe"
                    h.emit(addr[0], "scan", first)
                    body = b"<!doctype html><title>Admin Portal</title><h1>Sign in</h1>"
                    response = (
                        b"HTTP/1.1 200 OK\r\n"
                        b"Server: nginx/1.24.0\r\n"
                        b"Content-Type: text/html\r\n"
                        b"Content-Length: " + str(len(body)).encode() + b"\r\n"
                        b"Connection: close\r\n\r\n" + body
                    )
                    conn.sendall(response)
                except (socket.timeout, ConnectionResetError):
                    pass
        return handler

    def ftp(h):
        def handler(conn, addr):
            conn.settimeout(5)
            with conn:
                conn.sendall(b"220 HIVE-X FTP Service Ready\r\n")
                while True:
                    try:
                        data = conn.recv(4096)
                        if not data:
                            break
                        text = data.decode("utf-8", "replace").strip()
                        h.emit(addr[0], "ftp_command", text)
                        if text.upper().startswith("USER"):
                            conn.sendall(b"331 Password required\r\n")
                        elif text.upper().startswith("PASS"):
                            conn.sendall(b"230 Login successful\r\n")
                        elif text.upper().startswith("LIST"):
                            conn.sendall(b"150 Opening data connection\r\n226 Transfer complete\r\n")
                        else:
                            conn.sendall(b"200 Command OK\r\n")
                    except (socket.timeout, ConnectionResetError):
                        break
        return handler

    def smb(h):
        def handler(conn, addr):
            with conn:
                conn.settimeout(3)
                try:
                    data = conn.recv(4096)
                    h.emit(addr[0], "smb_probe", data.hex()[:120] if data else "connection")
                    conn.sendall(b"\xffSMBr\x00" + b"\x00" * 72)
                except (socket.timeout, ConnectionResetError):
                    pass
        return handler

    def mysql(h):
        def handler(conn, addr):
            with conn:
                conn.settimeout(5)
                try:
                    conn.sendall(b"\x0aHIVE-X-MySQL-8.0\x00")
                    data = conn.recv(4096)
                    h.emit(addr[0], "login_attempt", data.hex()[:120] if data else "handshake")
                except (socket.timeout, ConnectionResetError):
                    pass
        return handler

    def redis(h):
        def handler(conn, addr):
            conn.settimeout(5)
            with conn:
                while True:
                    try:
                        data = conn.recv(4096)
                        if not data:
                            break
                        text = data.decode("utf-8", "replace").strip()
                        h.emit(addr[0], "redis_command", text)
                        conn.sendall(b"$6\r\nPONG\r\n")
                    except (socket.timeout, ConnectionResetError):
                        break
        return handler

    start("SSH", 2222, ssh)
    start("HTTP", 8081, http)
    start("FTP", 2121, ftp)
    start("SMB", 4455, smb)
    start("MYSQL", 3307, mysql)
    start("REDIS", 6380, redis)
