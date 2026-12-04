package mailer

import (
	"bufio"
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

func TestSessionUpgradesToTLSBeforeMail(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	cmds := make(chan string, 16)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		write := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
		write("220 fake")
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				close(cmds)
				return
			}
			cmd := strings.ToUpper(strings.Fields(line + " x")[0])
			cmds <- cmd
			switch cmd {
			case "EHLO":
				write("250-fake")
				write("250 STARTTLS")
			case "STARTTLS":
				write("220 go ahead")
				_ = conn.SetReadDeadline(time.Now().Add(time.Second))
				_, _ = r.ReadByte()
				close(cmds)
				return
			default:
				write("250 ok")
			}
		}
	}()

	_, port, _ := net.SplitHostPort(ln.Addr().String())
	err = SendRaw(context.Background(), "127.0.0.1", port, "", "", "from@example.com", "to@example.com", []byte("hi"))
	if err == nil {
		t.Fatal("send succeeded against a server whose TLS handshake never completes")
	}
	var seen []string
	for c := range cmds {
		seen = append(seen, c)
	}
	if !strings.Contains(strings.Join(seen, " "), "STARTTLS") {
		t.Fatalf("client did not upgrade, commands: %v", seen)
	}
	for _, c := range seen {
		if c == "MAIL" || c == "RCPT" || c == "DATA" {
			t.Fatalf("client sent %s in plaintext, commands: %v", c, seen)
		}
	}
}
