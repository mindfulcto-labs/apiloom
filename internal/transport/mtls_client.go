package transport

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"
)

// ErrInvalidConfig indicates that the MTLSClientConfig is missing required fields.
var ErrInvalidConfig = errors.New("invalid mTLS client config")

// MTLSClientConfig holds paths to client cert, key, and optional CA bundle.
type MTLSClientConfig struct {
	CertFile string // client certificate PEM path (required)
	KeyFile  string // client private key PEM path (required)
	CAFile   string // CA bundle PEM for server verification (optional; system pool if empty)

	// Timeouts for the HTTP client.
	DialTimeout     time.Duration // default 10s
	ResponseTimeout time.Duration // default 30s
}

// MTLSClient wraps *http.Client with the mTLS configuration used to build it.
type MTLSClient struct {
	*http.Client
	cfg MTLSClientConfig
}

// NewMTLSClient builds an http.Client with mutual TLS transport.
// Validates config and loads cert at construction time (fail-fast).
// Certs are re-read from disk on every TLS handshake (hot-reload via GetClientCertificate).
// InsecureSkipVerify is never exposed or enabled.
func NewMTLSClient(cfg MTLSClientConfig) (*MTLSClient, error) {
	if cfg.CertFile == "" || cfg.KeyFile == "" {
		return nil, fmt.Errorf("creating mTLS client: %w", ErrInvalidConfig)
	}

	// Fail-fast: verify cert + key are readable and valid at startup.
	if _, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile); err != nil {
		return nil, fmt.Errorf("loading mTLS client certificate at startup: %w", err)
	}

	// Apply defaults.
	if cfg.DialTimeout == 0 {
		cfg.DialTimeout = 10 * time.Second
	}
	if cfg.ResponseTimeout == 0 {
		cfg.ResponseTimeout = 30 * time.Second
	}

	tlsCfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
		// GetClientCertificate loads from disk on every handshake for hot-reload support.
		GetClientCertificate: func(_ *tls.CertificateRequestInfo) (*tls.Certificate, error) {
			cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
			if err != nil {
				return nil, fmt.Errorf("loading client certificate for mTLS handshake: %w", err)
			}
			return &cert, nil
		},
	}

	// Load custom CA pool for server verification if provided.
	if cfg.CAFile != "" {
		caPEM, err := os.ReadFile(cfg.CAFile)
		if err != nil {
			return nil, fmt.Errorf("reading CA file %q: %w", cfg.CAFile, err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(caPEM) {
			return nil, fmt.Errorf("parsing CA file %q: no valid certificates found", cfg.CAFile)
		}
		tlsCfg.RootCAs = pool
	}

	dialer := &net.Dialer{
		Timeout:   cfg.DialTimeout,
		KeepAlive: 30 * time.Second,
	}

	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialer.DialContext(ctx, network, addr)
		},
		TLSClientConfig:     tlsCfg,
		TLSHandshakeTimeout: 10 * time.Second,
		MaxIdleConns:        10,
		IdleConnTimeout:     90 * time.Second,
	}

	httpClient := &http.Client{
		Transport: transport,
		Timeout:   cfg.ResponseTimeout,
	}

	return &MTLSClient{
		Client: httpClient,
		cfg:    cfg,
	}, nil
}
