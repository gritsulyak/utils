#!/usr/bin/env python3
"""
mailer.py — Send a file's contents via Gmail SMTP.

Usage:
    mailer.py <file> [receiver]

Positional arguments:
    file        Path to the file whose contents will be sent as the email body.
    receiver    Recipient email address. Defaults to the configured default_receiver.

Configuration is read from ~/.config/mailer/config.ini (or $XDG_CONFIG_HOME/mailer/config.ini).

Config format (INI):
    [gmail]
    username = your.email@gmail.com
    password = your_app_password
    default_receiver = recipient@example.com

    [smtp]
    host = smtp.gmail.com
    port = 587
    use_tls = true
"""

import configparser
import os
import smtplib
import sys
from email.mime.text import MIMEText
from pathlib import Path


def find_config_path() -> Path:
    """Locate the config file, checking XDG_CONFIG_HOME then ~/.config."""
    xdg = os.environ.get("XDG_CONFIG_HOME", "")
    candidates = []
    if xdg:
        candidates.append(Path(xdg) / "mailer" / "config.ini")
    candidates.append(Path.home() / ".config" / "mailer" / "config.ini")
    for p in candidates:
        if p.is_file():
            return p
    # Fall back to the first candidate so the error message is useful.
    return candidates[0]


def load_config(config_path: Path) -> dict:
    """Load and validate the config file. Returns a dict with keys:
    username, password, default_receiver, host, port, use_tls."""
    parser = configparser.ConfigParser()
    parser.read(str(config_path))

    if "gmail" not in parser:
        raise ValueError(f"Missing [gmail] section in {config_path}")
    gmail = parser["gmail"]
    for key in ("username", "password", "default_receiver"):
        if key not in gmail:
            raise ValueError(f"Missing 'gmail.{key}' in {config_path}")

    smtp = parser["smtp"] if "smtp" in parser else {}
    def _smtp_get(key: str, default: str) -> str:
        if isinstance(smtp, dict):
            return smtp.get(key, default)
        return smtp.get(key, default)

    return {
        "username": gmail["username"],
        "password": gmail["password"],
        "default_receiver": gmail["default_receiver"],
        "host": _smtp_get("host", "smtp.gmail.com"),
        "port": int(_smtp_get("port", "587")),
        "use_tls": _smtp_get("use_tls", "true").lower() in ("true", "1", "yes"),
    }


def send_email(cfg: dict, receiver: str, body: str, subject: str = "") -> None:
    """Send *body* as the plain-text email body to *receiver* via Gmail SMTP."""
    msg = MIMEText(body, _charset="utf-8")
    msg["From"] = cfg["username"]
    msg["To"] = receiver
    msg["Subject"] = subject or f"File sent via mailer.py"

    if cfg["use_tls"]:
        server = smtplib.SMTP(cfg["host"], cfg["port"])
        server.starttls()
    else:
        server = smtplib.SMTP(cfg["host"], cfg["port"])

    server.login(cfg["username"], cfg["password"])
    server.sendmail(cfg["username"], [receiver], msg.as_string())
    server.quit()


def main() -> int:
    if len(sys.argv) < 2:
        print(__doc__.strip(), file=sys.stderr)
        print("\nError: <file> argument is required.", file=sys.stderr)
        return 2

    file_path = Path(sys.argv[1])
    if not file_path.is_file():
        print(f"Error: file not found: {file_path}", file=sys.stderr)
        return 1

    receiver = sys.argv[2] if len(sys.argv) >= 3 else None

    try:
        cfg = load_config(find_config_path())
    except Exception as exc:
        print(f"Config error: {exc}", file=sys.stderr)
        return 1

    if receiver is None:
        receiver = cfg["default_receiver"]

    try:
        body = file_path.read_text(encoding="utf-8")
    except Exception as exc:
        print(f"Error reading file: {exc}", file=sys.stderr)
        return 1

    subject = f"File: {file_path.name}"
    try:
        send_email(cfg, receiver, body, subject)
    except Exception as exc:
        print(f"SMTP error: {exc}", file=sys.stderr)
        return 1

    print(f"Sent {file_path} -> {receiver}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
