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
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// TLSOptions holds common TLS settings for outbound client connections.
type TLSOptions struct {
	Enabled            bool
	InsecureSkipVerify bool
	CACert             string
	ClientCert         string
	ClientKey          string
}

// IsEnabled reports whether TLS or any custom TLS option is configured.
func (o TLSOptions) IsEnabled() bool {
	return o.Enabled ||
		o.InsecureSkipVerify ||
		strings.TrimSpace(o.CACert) != "" ||
		strings.TrimSpace(o.ClientCert) != "" ||
		strings.TrimSpace(o.ClientKey) != ""
}

// BuildTLSConfig constructs a *tls.Config from the configured TLS options.
// Returns nil without error if no custom TLS options are set and TLS is not
// explicitly enabled.
func (o TLSOptions) BuildTLSConfig() (*tls.Config, error) {
	if !o.IsEnabled() {
		return nil, nil
	}

	tlsCfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: o.InsecureSkipVerify,
	}

	caPath := expandHomePath(strings.TrimSpace(o.CACert))
	if caPath != "" {
		pemBytes, err := os.ReadFile(caPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read tls_ca_cert %q: %w", caPath, err)
		}
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		if !pool.AppendCertsFromPEM(pemBytes) {
			return nil, fmt.Errorf("failed to parse CA certificate(s) in %q", caPath)
		}
		tlsCfg.RootCAs = pool
	}

	certPath := expandHomePath(strings.TrimSpace(o.ClientCert))
	keyPath := expandHomePath(strings.TrimSpace(o.ClientKey))
	if (certPath == "") != (keyPath == "") {
		return nil, fmt.Errorf(
			"both tls_client_cert and tls_client_key must be set together",
		)
	}
	if certPath != "" && keyPath != "" {
		cert, err := tls.LoadX509KeyPair(certPath, keyPath)
		if err != nil {
			return nil, fmt.Errorf(
				"failed to load client certificate/key (%q, %q): %w",
				certPath, keyPath, err,
			)
		}
		tlsCfg.Certificates = []tls.Certificate{cert}
	}

	return tlsCfg, nil
}

// NewHTTPClient constructs an *http.Client with the given timeout and TLS
// configuration derived from these options.
func (o TLSOptions) NewHTTPClient(timeout time.Duration) (*http.Client, error) {
	tlsCfg, err := o.BuildTLSConfig()
	if err != nil {
		return nil, err
	}
	return BuildHTTPClient(tlsCfg, timeout), nil
}

// BuildHTTPClient constructs an *http.Client with the given timeout and
// optional *tls.Config.
func BuildHTTPClient(tlsCfg *tls.Config, timeout time.Duration) *http.Client {
	client := &http.Client{
		Timeout: timeout,
	}
	if tlsCfg == nil {
		return client
	}
	var transport *http.Transport
	if dt, ok := http.DefaultTransport.(*http.Transport); ok {
		transport = dt.Clone()
	} else {
		transport = &http.Transport{}
	}
	transport.TLSClientConfig = tlsCfg
	client.Transport = transport
	return client
}

// MQTTBrokerURL formats an MQTT broker URL for paho.mqtt.golang, selecting
// ssl:// when TLS is enabled (or if the host already specifies a TLS scheme)
// and tcp:// otherwise.
func MQTTBrokerURL(host string, port int, useTLS bool) string {
	trimmed := strings.TrimSpace(host)
	if strings.Contains(trimmed, "://") {
		return trimmed
	}
	scheme := "tcp"
	if useTLS {
		scheme = "ssl"
	}
	if port <= 0 {
		if useTLS {
			port = 8883
		} else {
			port = 1883
		}
	}
	return fmt.Sprintf("%s://%s:%d", scheme, trimmed, port)
}

func expandHomePath(path string) string {
	if path == "" {
		return ""
	}
	if path == "~" || strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if path == "~" {
				return home
			}
			return filepath.Join(home, path[2:])
		}
	}
	return path
}
