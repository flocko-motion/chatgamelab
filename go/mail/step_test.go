package mail

import (
	"bufio"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

// refusingServer is a mail server on localhost that answers the command
// starting with refused with answer, and any other with success.
func refusingServer(t *testing.T, refused, answer string) Server {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		write := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
		write("220 fake ESMTP")
		inData := false
		for lines := bufio.NewScanner(conn); lines.Scan(); {
			line := strings.ToUpper(lines.Text())
			switch {
			case inData && line != ".":
			case refused != "" && strings.HasPrefix(line, refused):
				inData = false
				write(answer)
			case strings.HasPrefix(line, "EHLO"):
				write("250-fake")
				write("250 AUTH PLAIN")
			case strings.HasPrefix(line, "AUTH"):
				write("235 welcome")
			case line == "DATA":
				inData = true
				write("354 go ahead")
			default:
				inData = false
				write("250 OK")
			}
		}
	}()
	return Server{Host: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port,
		User: "me@example.org", Password: "geheim"}
}

func TestAFailedMailNamesItsStep(t *testing.T) {
	for refused, want := range map[string]Step{
		"AUTH": StepLogin, "MAIL": StepSender, "RCPT": StepRecipient, "DATA": StepMessage, ".": StepMessage,
	} {
		t.Run(refused, func(t *testing.T) {
			server := refusingServer(t, refused, "550 5.7.1 not with me")
			err := Send(server, Message{To: "you@example.org", Subject: "Test", Body: "Hello"})
			var failure *StepError
			if !errors.As(err, &failure) {
				t.Fatalf("got %v, want a StepError", err)
			}
			if failure.Step != want {
				t.Errorf("step %q, want %q", failure.Step, want)
			}
			if !strings.Contains(err.Error(), "not with me") {
				t.Errorf("the server's answer is missing: %v", err)
			}
			if strings.Contains(err.Error(), "geheim") {
				t.Errorf("the password shows: %v", err)
			}
		})
	}
}

func TestAnUnreachableServerFailsToConnect(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()

	var failure *StepError
	if err := Send(Server{Host: "127.0.0.1", Port: port}, Message{To: "you@example.org"}); !errors.As(err, &failure) || failure.Step != StepConnect {
		t.Errorf("got %v, want a failure to connect", err)
	}
}

func TestAnAcceptedMailIsDeliveredHoweverTheSessionEnds(t *testing.T) {
	server := refusingServer(t, "QUIT", "421 going down")
	if err := Send(server, Message{To: "you@example.org", Subject: "Test", Body: "Hello"}); err != nil {
		t.Errorf("the server accepted the mail, yet: %v", err)
	}
}
