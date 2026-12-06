package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/smtp"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/ini.v1"
)

type Config struct {
	Username       string
	Password       string
	DefaultReceiver string
	Host           string
	Port           int
	UseTLS         bool
}

func findConfigPath() string {
	xdg := os.Getenv("XDG_CONFIG_HOME")
	candidates := []string{}
	if xdg != "" {
		candidates = append(candidates, filepath.Join(xdg, "mailer", "config.ini"))
	}
	candidates = append(candidates, filepath.Join(os.Getenv("HOME"), ".config", "mailer", "config.ini"))
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return candidates[0]
}

func loadConfig(path string) (*Config, error) {
	cfg, err := ini.Load(path)
	if err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	gmail := cfg.Section("gmail")
	if gmail == nil {
		return nil, fmt.Errorf("missing [gmail] section in %s", path)
	}

	username := gmail.Key("username").String()
	password := gmail.Key("password").String()
	defaultReceiver := gmail.Key("default_receiver").String()

	if username == "" || password == "" || defaultReceiver == "" {
		return nil, fmt.Errorf("missing required gmail fields in %s", path)
	}

	host := "smtp.gmail.com"
	port := 587
	useTLS := true

	if smtpSec := cfg.Section("smtp"); smtpSec != nil {
		if h := smtpSec.Key("host").String(); h != "" {
			host = h
		}
		if p := smtpSec.Key("port").String(); p != "" {
			if n, err := strconv.Atoi(p); err == nil {
				port = n
			}
		}
		if t := smtpSec.Key("use_tls").String(); t != "" {
			useTLS = strings.ToLower(t) == "true" || t == "1" || strings.ToLower(t) == "yes"
		}
	}

	return &Config{
		Username:        username,
		Password:        password,
		DefaultReceiver: defaultReceiver,
		Host:            host,
		Port:            port,
		UseTLS:          useTLS,
	}, nil
}

func sendEmail(cfg *Config, receiver, body, subject string) error {
	auth := smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)

	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)

	var msg strings.Builder
	msg.WriteString(fmt.Sprintf("From: %s\r\n", cfg.Username))
	msg.WriteString(fmt.Sprintf("To: %s\r\n", receiver))
	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	msg.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	msg.WriteString("\r\n")
	msg.WriteString(body)

	if cfg.UseTLS {
		conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: cfg.Host})
		if err != nil {
			return fmt.Errorf("TLS dial: %w", err)
		}
		client, err := smtp.NewClient(conn, cfg.Host)
		if err != nil {
			return fmt.Errorf("SMTP client: %w", err)
		}
		defer client.Close()
		if err = client.StartTLS(nil); err != nil {
			return fmt.Errorf("STARTTLS: %w", err)
		}
		if err = client.Auth(auth); err != nil {
			return fmt.Errorf("auth: %w", err)
		}
		if err = client.Mail(cfg.Username); err != nil {
			return fmt.Errorf("mail: %w", err)
		}
		if err = client.Rcpt(receiver); err != nil {
			return fmt.Errorf("rcpt: %w", err)
		}
		w, err := client.Data()
		if err != nil {
			return fmt.Errorf("data: %w", err)
		}
		io.WriteString(w, msg.String())
		w.Close()
		return nil
	}

	return smtp.SendMail(addr, auth, cfg.Username, []string{receiver}, []byte(msg.String()))
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "mailer_go — Send a file's contents via Gmail SMTP.")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Usage:")
		fmt.Fprintln(os.Stderr, "    mailer_go <file> [receiver]")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Config: ~/.config/mailer/config.ini")
		fmt.Fprintln(os.Stderr, "Error: <file> argument is required.")
		os.Exit(2)
	}

	filePath := os.Args[1]
	info, err := os.Stat(filePath)
	if err != nil || info.IsDir() {
		fmt.Fprintf(os.Stderr, "Error: file not found: %s\n", filePath)
		os.Exit(1)
	}

	receiver := ""
	if len(os.Args) >= 3 {
		receiver = os.Args[2]
	}

	cfg, err := loadConfig(findConfigPath())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Config error: %v\n", err)
		os.Exit(1)
	}

	if receiver == "" {
		receiver = cfg.DefaultReceiver
	}

	bodyBytes, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}
	body := string(bodyBytes)

	subject := fmt.Sprintf("File: %s", filepath.Base(filePath))
	if err := sendEmail(cfg, receiver, body, subject); err != nil {
		fmt.Fprintf(os.Stderr, "SMTP error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Sent %s -> %s\n", filePath, receiver)
}
