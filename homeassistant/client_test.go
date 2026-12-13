// Copyright 2026 - Brady Catherman
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package homeassistant

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/liquidgecka/homehub/config"
)

func TestEntityStateHelpers(t *testing.T) {
	s := EntityState{
		EntityID: "light.kitchen",
		State:    "on",
		Attributes: map[string]interface{}{
			"friendly_name": "Kitchen Ceiling",
			"brightness":    128.0,
		},
	}
	if s.Domain() != "light" {
		t.Errorf("Domain() = %q, want light", s.Domain())
	}
	if s.FriendlyName("") != "Kitchen Ceiling" {
		t.Errorf("FriendlyName('') = %q", s.FriendlyName(""))
	}
	if s.FriendlyName("Custom") != "Custom" {
		t.Errorf("FriendlyName('Custom') = %q", s.FriendlyName("Custom"))
	}
	if !s.IsActive() {
		t.Error("expected light on to be active")
	}
	if b, ok := s.FloatAttr("brightness"); !ok || b != 128.0 {
		t.Errorf("FloatAttr = %v, %v", b, ok)
	}
}

func TestClientRESTAndWebSocket(t *testing.T) {
	var mu sync.Mutex
	var serviceCalls []string
	var lastTemp float64

	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/websocket" {
				conn, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer conn.Close()

				_ = conn.WriteJSON(map[string]string{"type": "auth_required"})
				var auth struct {
					AccessToken string `json:"access_token"`
				}
				if err := conn.ReadJSON(&auth); err != nil ||
					auth.AccessToken != "test-token" {
					_ = conn.WriteJSON(map[string]string{"type": "auth_invalid"})
					return
				}
				_ = conn.WriteJSON(map[string]string{"type": "auth_ok"})

				var sub map[string]interface{}
				if err := conn.ReadJSON(&sub); err != nil {
					return
				}
				_ = conn.WriteJSON(map[string]interface{}{
					"id":      1,
					"type":    "result",
					"success": true,
				})

				// Push a live state change for a subscribed entity and an
				// unsubscribed one.
				_ = conn.WriteJSON(map[string]interface{}{
					"type": "event",
					"event": map[string]interface{}{
						"event_type": "state_changed",
						"data": map[string]interface{}{
							"new_state": map[string]interface{}{
								"entity_id": "light.ignored",
								"state":     "on",
							},
						},
					},
				})
				_ = conn.WriteJSON(map[string]interface{}{
					"type": "event",
					"event": map[string]interface{}{
						"event_type": "state_changed",
						"data": map[string]interface{}{
							"new_state": map[string]interface{}{
								"entity_id": "light.kitchen",
								"state":     "off",
							},
						},
					},
				})
				for {
					if _, _, err := conn.ReadMessage(); err != nil {
						return
					}
				}
			}

			if r.Header.Get("Authorization") != "Bearer test-token" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			switch r.URL.Path {
			case "/api/states":
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode([]EntityState{
					{
						EntityID: "light.kitchen",
						State:    "on",
						Attributes: map[string]interface{}{
							"friendly_name": "Kitchen",
						},
					},
					{
						EntityID: "lock.front_door",
						State:    "locked",
					},
				})
			default:
				var body map[string]interface{}
				_ = json.NewDecoder(r.Body).Decode(&body)
				mu.Lock()
				serviceCalls = append(serviceCalls, r.URL.Path)
				if temp, ok := body["temperature"].(float64); ok {
					lastTemp = temp
				}
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`[]`))
			}
		},
	))
	defer srv.Close()

	client := NewClient(srv.URL, "test-token")
	ctx := context.Background()

	states, err := client.GetStates(ctx)
	if err != nil {
		t.Fatalf("GetStates failed: %v", err)
	}
	if len(states) != 2 || states["light.kitchen"].State != "on" {
		t.Fatalf("unexpected states: %+v", states)
	}

	if err := client.ToggleOrActivate(
		ctx, states["light.kitchen"],
	); err != nil {
		t.Fatalf("Toggle light failed: %v", err)
	}
	if err := client.ToggleOrActivate(
		ctx, states["lock.front_door"],
	); err != nil {
		t.Fatalf("Toggle lock failed: %v", err)
	}
	if err := client.ToggleOrActivate(
		ctx, EntityState{EntityID: "scene.movie"},
	); err != nil {
		t.Fatalf("Activate scene failed: %v", err)
	}
	if err := client.ToggleOrActivate(
		ctx, EntityState{EntityID: "cover.garage", State: "open"},
	); err != nil {
		t.Fatalf("Toggle cover failed: %v", err)
	}
	if err := client.SetClimateTemperature(
		ctx, "climate.main", 71,
	); err != nil {
		t.Fatalf("SetClimateTemperature failed: %v", err)
	}

	mu.Lock()
	gotCalls := append([]string{}, serviceCalls...)
	gotTemp := lastTemp
	mu.Unlock()

	wantCalls := []string{
		"/api/services/light/toggle",
		"/api/services/lock/unlock",
		"/api/services/scene/turn_on",
		"/api/services/cover/close_cover",
		"/api/services/climate/set_temperature",
	}
	if len(gotCalls) != len(wantCalls) {
		t.Fatalf("got calls %v, want %v", gotCalls, wantCalls)
	}
	for i := range wantCalls {
		if gotCalls[i] != wantCalls[i] {
			t.Errorf("call[%d] = %s, want %s", i, gotCalls[i], wantCalls[i])
		}
	}
	if gotTemp != 71 {
		t.Errorf("lastTemp = %v, want 71", gotTemp)
	}

	// Test WebSocket subscription + clean cancellation.
	wsCtx, wsCancel := context.WithCancel(context.Background())
	defer wsCancel()
	changes := make(chan EntityState, 4)
	done := make(chan struct{})
	go func() {
		client.SubscribeStateChanges(
			wsCtx,
			map[string]bool{"light.kitchen": true},
			func(s EntityState) { changes <- s },
			nil,
		)
		close(done)
	}()

	select {
	case ev := <-changes:
		if ev.EntityID != "light.kitchen" || ev.State != "off" {
			t.Errorf("unexpected WS event: %+v", ev)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for WS state_changed event")
	}

	wsCancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("SubscribeStateChanges did not exit after cancel")
	}
}

func TestClientErrorsAndDomains(t *testing.T) {
	ctx := context.Background()

	// Empty base URL fails fast.
	emptyClient := NewClient("", "")
	if _, err := emptyClient.GetStates(ctx); err == nil {
		t.Error("expected error from GetStates with empty URL")
	}
	if err := emptyClient.CallService(
		ctx, "light", "toggle", map[string]interface{}{},
	); err == nil {
		t.Error("expected error from CallService with empty URL")
	}

	// HTTP error responses.
	errSrv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		},
	))
	defer errSrv.Close()

	errClient := NewClient(errSrv.URL, "bad")
	if _, err := errClient.GetStates(ctx); err == nil {
		t.Error("expected error on 401 GetStates")
	}
	if err := errClient.CallService(
		ctx, "switch", "toggle", map[string]interface{}{},
	); err == nil {
		t.Error("expected error on 401 CallService")
	}

	// Additional domain actions.
	var mu sync.Mutex
	var paths []string
	okSrv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			paths = append(paths, r.URL.Path)
			mu.Unlock()
			_, _ = w.Write([]byte(`[]`))
		},
	))
	defer okSrv.Close()

	okClient := NewClient(okSrv.URL, "tok")
	cases := []EntityState{
		{EntityID: "switch.porch", State: "off"},
		{EntityID: "fan.bedroom", State: "on"},
		{EntityID: "input_boolean.guest", State: "off"},
		{EntityID: "button.doorbell"},
		{EntityID: "input_button.sync"},
		{EntityID: "lock.back_door", State: "unlocked"},
		{EntityID: "cover.blinds", State: "closed"},
	}
	for _, st := range cases {
		if err := okClient.ToggleOrActivate(ctx, st); err != nil {
			t.Errorf("ToggleOrActivate(%s) failed: %v", st.EntityID, err)
		}
	}
	if err := okClient.ToggleOrActivate(
		ctx, EntityState{EntityID: "sensor.temp", State: "70"},
	); err == nil {
		t.Error("expected error for non-interactive sensor domain")
	}

	wantPaths := []string{
		"/api/services/switch/toggle",
		"/api/services/fan/toggle",
		"/api/services/input_boolean/toggle",
		"/api/services/button/press",
		"/api/services/input_button/press",
		"/api/services/lock/lock",
		"/api/services/cover/open_cover",
	}
	mu.Lock()
	gotPaths := append([]string{}, paths...)
	mu.Unlock()
	if len(gotPaths) != len(wantPaths) {
		t.Fatalf("got paths %v, want %v", gotPaths, wantPaths)
	}
	for i := range wantPaths {
		if gotPaths[i] != wantPaths[i] {
			t.Errorf("path[%d] = %s, want %s", i, gotPaths[i], wantPaths[i])
		}
	}

	// websocketURL schemes.
	wsCases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"https://ha.local:8123", "wss://ha.local:8123/api/websocket", false},
		{"http://ha.local:8123/", "ws://ha.local:8123/api/websocket", false},
		{"ws://ha.local:8123", "ws://ha.local:8123/api/websocket", false},
		{"ftp://ha.local", "", true},
	}
	for _, tc := range wsCases {
		got, err := websocketURL(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("websocketURL(%q) err=%v, wantErr=%v",
				tc.in, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("websocketURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	// WebSocket auth_invalid error.
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	wsSrv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			conn, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			defer conn.Close()
			_ = conn.WriteJSON(map[string]string{"type": "auth_required"})
			var msg map[string]interface{}
			_ = conn.ReadJSON(&msg)
			_ = conn.WriteJSON(map[string]string{"type": "auth_invalid"})
		},
	))
	defer wsSrv.Close()

	wsURL, _ := websocketURL(wsSrv.URL)
	if err := errClient.subscribeOnce(
		ctx, wsURL, map[string]bool{}, nil, nil,
	); err == nil {
		t.Error("expected subscribeOnce to fail on auth_invalid")
	}
}

func TestClientTLS(t *testing.T) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	srv := httptest.NewTLSServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/websocket" {
				conn, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer conn.Close()
				_ = conn.WriteJSON(map[string]string{"type": "auth_required"})
				var auth struct {
					AccessToken string `json:"access_token"`
				}
				if err := conn.ReadJSON(&auth); err != nil ||
					auth.AccessToken != "tls-token" {
					_ = conn.WriteJSON(map[string]string{"type": "auth_invalid"})
					return
				}
				_ = conn.WriteJSON(map[string]string{"type": "auth_ok"})
				var sub map[string]interface{}
				if err := conn.ReadJSON(&sub); err != nil {
					return
				}
				_ = conn.WriteJSON(map[string]interface{}{
					"type": "event",
					"event": map[string]interface{}{
						"event_type": "state_changed",
						"data": map[string]interface{}{
							"new_state": map[string]interface{}{
								"entity_id": "light.porch",
								"state":     "on",
							},
						},
					},
				})
				time.Sleep(150 * time.Millisecond)
				return
			}
			if r.URL.Path == "/api/states" {
				_ = json.NewEncoder(w).Encode([]EntityState{
					{EntityID: "light.porch", State: "off"},
				})
				return
			}
			w.WriteHeader(http.StatusNotFound)
		},
	))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Default client without custom CA should reject self-signed TLS cert.
	defaultClient := NewClient(srv.URL, "tls-token")
	if _, err := defaultClient.GetStates(ctx); err == nil {
		t.Fatal("expected default client to fail against self-signed TLS")
	}

	// Write test server's certificate as a custom CA PEM file.
	caPath := filepath.Join(t.TempDir(), "ha-ca.pem")
	caPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: srv.Certificate().Raw,
	})
	if err := os.WriteFile(caPath, caPEM, 0600); err != nil {
		t.Fatalf("failed to write CA cert: %v", err)
	}

	// Client with custom CA succeeds for both HTTPS REST and WSS WebSocket.
	caClient, err := NewClientWithTLS(srv.URL, "tls-token", config.TLSOptions{
		CACert: caPath,
	})
	if err != nil {
		t.Fatalf("NewClientWithTLS failed: %v", err)
	}
	states, err := caClient.GetStates(ctx)
	if err != nil {
		t.Fatalf("GetStates with custom CA failed: %v", err)
	}
	if states["light.porch"].State != "off" {
		t.Errorf("unexpected state: %+v", states["light.porch"])
	}

	wsURL, err := websocketURL(srv.URL)
	if err != nil {
		t.Fatalf("websocketURL failed: %v", err)
	}
	gotCh := make(chan EntityState, 1)
	_ = caClient.subscribeOnce(
		ctx,
		wsURL,
		map[string]bool{"light.porch": true},
		func(st EntityState) {
			select {
			case gotCh <- st:
			default:
			}
		},
		nil,
	)
	select {
	case st := <-gotCh:
		if st.EntityID != "light.porch" || st.State != "on" {
			t.Errorf("unexpected WS event: %+v", st)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for WSS state_changed event")
	}

	// Client with InsecureSkipVerify also succeeds.
	skipClient, err := NewClientWithTLS(srv.URL, "tls-token", config.TLSOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		t.Fatalf("NewClientWithTLS(skip) failed: %v", err)
	}
	if _, err := skipClient.GetStates(ctx); err != nil {
		t.Fatalf("GetStates with InsecureSkipVerify failed: %v", err)
	}
}
