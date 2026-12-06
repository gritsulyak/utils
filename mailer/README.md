# mailer

A small Python utility that sends the contents of a file via Gmail SMTP.

## Install

```bash
# The script lives here:
#   ~/mailer/mailer.py
# A copy (or symlink) is placed in ~/bin/mailer/mailer.py so it is on PATH.

# Ensure ~/bin/mailer is on your PATH (add to ~/.bashrc / ~/.zshrc):
export PATH="$HOME/bin/mailer:$PATH"
```

## Config

Configuration file: `~/.config/mailer/config.ini`

```ini
[gmail]
username = your.email@gmail.com
password = your_app_password
default_receiver = recipient@example.com

[smtp]
host = smtp.gmail.com
port = 587
use_tls = true
```

> **Important:** Gmail requires an **App Password** for SMTP. Create one at
> https://myaccount.google.com/apppasswords (you need 2-Step Verification enabled).

## Usage

```bash
mailer.py <file> [receiver]
```

- `<file>` — path to the file whose contents will be the email body (required).
- `[receiver]` — recipient email address. If omitted, the `default_receiver` from the config is used.

### Examples

```bash
# Send notes.txt to the configured default receiver
mailer.py notes.txt

# Send report.csv to a specific recipient
mailer.py report.csv alice@example.com
```

## How it works

1. Reads the file content as UTF-8 text.
2. Connects to Gmail's SMTP server (`smtp.gmail.com:587`, STARTTLS).
3. Authenticates with the configured username / app password.
4. Sends the file content as the plain-text body with `Subject: File: <filename>`.

## Requirements

- Python 3.6+ (uses only the standard library: `configparser`, `smtplib`, `email`).
- A Gmail account with an App Password.

## License

MIT
