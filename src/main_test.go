package main

import (
	"io"
	"net/http"
	"strings"
	"testing"

	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
)

type receiveBody struct {
	io.Reader
	closed bool
}

func (b *receiveBody) Close() error {
	b.closed = true
	return nil
}

func TestScheduledReceiveLogsOnlyStatus(t *testing.T) {
	hooks := log.StandardLogger().ReplaceHooks(make(log.LevelHooks))
	hook := logtest.NewGlobal()
	t.Cleanup(func() { log.StandardLogger().ReplaceHooks(hooks) })
	for _, status := range []int{http.StatusOK, http.StatusBadRequest} {
		hook.Reset()
		body := &receiveBody{Reader: strings.NewReader(`{"error":"private-message-text"}`)}
		logScheduledReceiveResponse("+15551230000", &http.Response{StatusCode: status, Body: body})
		if !body.closed {
			t.Error("receive response body was not closed")
		}
		entries := hook.AllEntries()
		if status == http.StatusOK {
			if len(entries) != 0 {
				t.Error("successful receive should not log an error")
			}
		} else {
			if len(entries) != 1 || entries[0].Data["status"] != status || entries[0].Data["number"] != "+15551230000" {
				t.Fatal("expected receive status and account")
			}
			formatted, err := entries[0].String()
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(formatted, "private-message-text") {
				t.Error("receive log contains message text")
			}
		}
	}
}
