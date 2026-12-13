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

package config

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeTestCertPair(t *testing.T, dir string) (certPath, keyPath string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}
	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "homehub-test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		IsCA:         true,
	}
	der, err := x509.CreateCertificate(
		rand.Reader, &tmpl, &tmpl, &priv.PublicKey, priv,
	)
	if err != nil {
		t.Fatalf("failed to create cert: %v", err)
	}

	certPath = filepath.Join(dir, "cert.pem")
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if err := os.WriteFile(certPath, certPEM, 0600); err != nil {
		t.Fatalf("failed to write cert: %v", err)
	}

	keyBytes, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		t.Fatalf("failed to marshal key: %v", err)
	}
	keyPath = filepath.Join(dir, "key.pem")
	keyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: keyBytes,
	})
	if err := os.WriteFile(keyPath, keyPEM, 0600); err != nil {
		t.Fatalf("failed to write key: %v", err)
	}
	return certPath, keyPath
}

func TestTLSOptions_BuildTLSConfig(t *testing.T) {
	t.Run("Disabled returns nil", func(t *testing.T) {
		cfg, err := (TLSOptions{}).BuildTLSConfig()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg != nil {
			t.Fatalf("expected nil tls.Config, got %+v", cfg)
		}
	})

	t.Run("InsecureSkipVerify", func(t *testing.T) {
		cfg, err := (TLSOptions{
			Enabled:            true,
			InsecureSkipVerify: true,
		}).BuildTLSConfig()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg == nil || !cfg.InsecureSkipVerify ||
			cfg.MinVersion != tls.VersionTLS12 {
			t.Fatalf("unexpected tls.Config: %+v", cfg)
		}
	})

	t.Run("Custom CA and mTLS client cert", func(t *testing.T) {
		dir := t.TempDir()
		certPath, keyPath := writeTestCertPair(t, dir)

		cfg, err := (TLSOptions{
			CACert:     certPath,
			ClientCert: certPath,
			ClientKey:  keyPath,
		}).BuildTLSConfig()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg == nil || cfg.RootCAs == nil || len(cfg.Certificates) != 1 {
			t.Fatalf("expected RootCAs and 1 client cert, got %+v", cfg)
		}
	})

	t.Run("Errors on missing CA or mismatched client cert/key", func(t *testing.T) {
		dir := t.TempDir()
		certPath, _ := writeTestCertPair(t, dir)

		if _, err := (TLSOptions{CACert: "/nonexistent/ca.pem"}).BuildTLSConfig(); err == nil {
			t.Error("expected error for missing CA cert")
		}
		if _, err := (TLSOptions{ClientCert: certPath}).BuildTLSConfig(); err == nil {
			t.Error("expected error when ClientKey is missing")
		}
	})
}

func TestMQTTBrokerURL(t *testing.T) {
	cases := []struct {
		host   string
		port   int
		useTLS bool
		want   string
	}{
		{"mqtt.local", 0, false, "tcp://mqtt.local:1883"},
		{"mqtt.local", 1885, false, "tcp://mqtt.local:1885"},
		{"mqtt.local", 0, true, "ssl://mqtt.local:8883"},
		{"mqtt.local", 8884, true, "ssl://mqtt.local:8884"},
		{"ssl://mqtt.local:8883", 1883, true, "ssl://mqtt.local:8883"},
	}
	for _, tc := range cases {
		if got := MQTTBrokerURL(tc.host, tc.port, tc.useTLS); got != tc.want {
			t.Errorf("MQTTBrokerURL(%q, %d, %v) = %q, want %q",
				tc.host, tc.port, tc.useTLS, got, tc.want)
		}
	}
}

func TestResolveHomeAssistantMQTT_TLSFallback(t *testing.T) {
	cfg := DefaultConfig()
	cfg.HomeAssistant.MQTT.Enabled = true
	cfg.Security.FrigateMQTT = FrigateMqttConfig{
		Host:                  "mqtt.local",
		TLS:                   true,
		TLSInsecureSkipVerify: true,
		TLSCACert:             "/etc/ssl/ca.pem",
		TLSClientCert:         "/etc/ssl/client.pem",
		TLSClientKey:          "/etc/ssl/client.key",
	}

	res := cfg.ResolveHomeAssistantMQTT()
	if !res.TLS || !res.TLSInsecureSkipVerify ||
		res.TLSCACert != "/etc/ssl/ca.pem" ||
		res.TLSClientCert != "/etc/ssl/client.pem" ||
		res.TLSClientKey != "/etc/ssl/client.key" {
		t.Errorf("expected TLS fallback settings, got %+v", res)
	}
	if res.Port != 8883 {
		t.Errorf("expected default TLS port 8883, got %d", res.Port)
	}
}
