package wsocket_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	ws "github.com/helto4real/go-hassclient/internal/wsocket"
)

// The answer to get_states holds every entity in one message, and it is several
// megabytes in a large Home Assistant installation.
func TestReadLargeMessage(t *testing.T) {
	want := bytes.Repeat([]byte("x"), 16<<20)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		conn.WriteMessage(1, want)
		conn.ReadMessage() // Keep the connection open until the client closes it
	}))
	defer server.Close()

	client := ws.ConnectWS(strings.TrimPrefix(server.URL, "http://"), "/", false)
	if client == nil {
		t.Fatal("could not connect")
	}
	defer client.Close()

	type answer struct {
		message []byte
		ok      bool
	}
	read := make(chan answer, 1)
	go func() {
		message, ok := client.Read()
		read <- answer{message, ok}
	}()

	select {
	case got := <-read:
		if !got.ok {
			t.Fatal("the connection was closed instead of delivering the message")
		}
		if !bytes.Equal(want, got.message) {
			t.Fatalf("got %d bytes, want %d", len(got.message), len(want))
		}
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for the message")
	}
}
