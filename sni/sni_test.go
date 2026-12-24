package sni

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gorilla/websocket"
)

func TestReadMemoryDisconnectsAfterResponseFailure(t *testing.T) {
	var connections atomic.Int32
	upgrader := websocket.Upgrader{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade websocket: %v", err)
			return
		}
		defer conn.Close()
		connection := connections.Add(1)
		for {
			var request Request
			if err := conn.ReadJSON(&request); err != nil {
				return
			}
			switch request.Opcode {
			case "DeviceList":
				if err := conn.WriteJSON(DeviceListResponse{Results: []string{"RetroArch"}}); err != nil {
					t.Errorf("write device list: %v", err)
					return
				}
			case "GetAddress":
				if connection == 1 {
					return
				}
				if err := conn.WriteMessage(websocket.BinaryMessage, []byte{0x02}); err != nil {
					t.Errorf("write memory response: %v", err)
					return
				}
			}
		}
	}))
	defer server.Close()

	client := NewClient("ws" + strings.TrimPrefix(server.URL, "http"))
	defer client.Close()
	if err := client.Connect(); err != nil {
		t.Fatal(err)
	}
	if _, err := client.ReadMemory(0x0998, 1); err == nil {
		t.Fatal("expected read failure after server closes connection")
	}
	if client.IsConnected() || client.AttachedDevice() != "" {
		t.Fatal("client still reports an attached device after read failure")
	}
	if err := client.Connect(); err != nil {
		t.Fatalf("reconnect: %v", err)
	}
	data, err := client.ReadMemory(0x0998, 1)
	if err != nil || len(data) != 1 || data[0] != 0x02 {
		t.Fatalf("read after reconnect = % X, %v; want 02", data, err)
	}
}

func TestCheckEventsReturnsMemoryReadError(t *testing.T) {
	client := NewClient("")

	events, err := client.CheckEvents([]EventDefinition{{
		Name:    "unavailable event",
		Address: 0x0998,
		Value:   []byte{0x01},
		Action:  "split",
	}})
	if err == nil {
		t.Fatal("expected CheckEvents to report the memory read failure")
	}
	if len(events) != 0 {
		t.Fatalf("CheckEvents returned events %v, want none", events)
	}
}
