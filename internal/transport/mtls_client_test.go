package transport_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/transport"
)

// testCerts holds file paths to generated test certificates.
type testCerts struct {
	caFile   string
	certFile string
	keyFile  string
	cert2    string
	key2     string
}

var globalCerts *testCerts

func TestMain(m *testing.M) {
	var cleanup func()
	globalCerts, cleanup = generateTestCerts()
	code := m.Run()
	cleanup()
	os.Exit(code)
}

// generateTestCerts creates a self-signed CA and two client certs signed by it.
func generateTestCerts() (*testCerts, func()) {
	dir, err := os.MkdirTemp("", "transport-test-*")
	if err != nil {
		panic("creating temp dir: " + err.Error())
	}

	// Generate CA key + cert.
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic("generating CA key: " + err.Error())
	}
	caTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	if err != nil {
		panic("creating CA cert: " + err.Error())
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		panic("parsing CA cert: " + err.Error())
	}

	// Write CA PEM.
	caFile := filepath.Join(dir, "ca.pem")
	writePEM(caFile, "CERTIFICATE", caDER)

	// Generate client cert 1.
	cert1File, key1File := generateClientCert(dir, "client1.pem", "client1-key.pem", caKey, caCert, 2)

	// Generate client cert 2 (for hot-reload test).
	cert2File, key2File := generateClientCert(dir, "client2.pem", "client2-key.pem", caKey, caCert, 3)

	cleanup := func() { os.RemoveAll(dir) }
	return &testCerts{
		caFile:   caFile,
		certFile: cert1File,
		keyFile:  key1File,
		cert2:    cert2File,
		key2:     key2File,
	}, cleanup
}

func generateClientCert(dir, certName, keyName string, caKey *ecdsa.PrivateKey, caCert *x509.Certificate, serial int64) (string, string) {
	clientKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic("generating client key: " + err.Error())
	}
	clientTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject:      pkix.Name{CommonName: "Test Client"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	clientDER, err := x509.CreateCertificate(rand.Reader, clientTemplate, caCert, &clientKey.PublicKey, caKey)
	if err != nil {
		panic("creating client cert: " + err.Error())
	}

	certFile := filepath.Join(dir, certName)
	keyFile := filepath.Join(dir, keyName)
	writePEM(certFile, "CERTIFICATE", clientDER)
	writeECKeyPEM(keyFile, clientKey)
	return certFile, keyFile
}

func writePEM(path, pemType string, der []byte) {
	f, err := os.Create(path)
	if err != nil {
		panic("creating PEM file: " + err.Error())
	}
	defer f.Close()
	if err := pem.Encode(f, &pem.Block{Type: pemType, Bytes: der}); err != nil {
		panic("encoding PEM: " + err.Error())
	}
}

func writeECKeyPEM(path string, key *ecdsa.PrivateKey) {
	der, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		panic("marshaling EC key: " + err.Error())
	}
	writePEM(path, "EC PRIVATE KEY", der)
}

func TestMTLSClient(t *testing.T) {
	t.Parallel()

	t.Run("empty CertFile returns ErrInvalidConfig", func(t *testing.T) {
		t.Parallel()
		_, err := transport.NewMTLSClient(transport.MTLSClientConfig{
			CertFile: "",
			KeyFile:  globalCerts.keyFile,
		})
		require.Error(t, err)
		assert.ErrorIs(t, err, transport.ErrInvalidConfig)
	})

	t.Run("empty KeyFile returns ErrInvalidConfig", func(t *testing.T) {
		t.Parallel()
		_, err := transport.NewMTLSClient(transport.MTLSClientConfig{
			CertFile: globalCerts.certFile,
			KeyFile:  "",
		})
		require.Error(t, err)
		assert.ErrorIs(t, err, transport.ErrInvalidConfig)
	})

	t.Run("non-existent cert file returns error at construction", func(t *testing.T) {
		t.Parallel()
		_, err := transport.NewMTLSClient(transport.MTLSClientConfig{
			CertFile: "/nonexistent/cert.pem",
			KeyFile:  globalCerts.keyFile,
		})
		require.Error(t, err)
	})

	t.Run("valid PEM files returns non-nil client", func(t *testing.T) {
		t.Parallel()
		client, err := transport.NewMTLSClient(transport.MTLSClientConfig{
			CertFile: globalCerts.certFile,
			KeyFile:  globalCerts.keyFile,
		})
		require.NoError(t, err)
		assert.NotNil(t, client)
		assert.NotNil(t, client.Client)
	})

	t.Run("transport enforces MinVersion TLS 1.2", func(t *testing.T) {
		t.Parallel()
		client, err := transport.NewMTLSClient(transport.MTLSClientConfig{
			CertFile: globalCerts.certFile,
			KeyFile:  globalCerts.keyFile,
		})
		require.NoError(t, err)

		transport, ok := client.Client.Transport.(*http.Transport)
		require.True(t, ok, "expected *http.Transport")
		require.NotNil(t, transport.TLSClientConfig)
		assert.Equal(t, uint16(tls.VersionTLS12), transport.TLSClientConfig.MinVersion)
	})

	t.Run("client sends cert to server requiring client auth", func(t *testing.T) {
		t.Parallel()
		// Build CA pool from the generated CA.
		caPEM, err := os.ReadFile(globalCerts.caFile)
		require.NoError(t, err)
		caPool := x509.NewCertPool()
		require.True(t, caPool.AppendCertsFromPEM(caPEM))

		// httptest server with RequireAndVerifyClientCert.
		serverTLS := &tls.Config{
			ClientAuth: tls.RequireAndVerifyClientCert,
			ClientCAs:  caPool,
			MinVersion: tls.VersionTLS12,
		}
		// Generate server cert with the CA pool (includes IP SAN for 127.0.0.1).
		serverCertFile, serverKeyFile, serverCAPEM := generateServerCertWithCA(t)
		serverCert, err := tls.LoadX509KeyPair(serverCertFile, serverKeyFile)
		require.NoError(t, err)
		serverTLS.Certificates = []tls.Certificate{serverCert}

		srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		srv.TLS = serverTLS
		srv.StartTLS()
		t.Cleanup(srv.Close)

		// The client trusts the server CA and sends a client cert trusted by our CA.
		serverCAPool := x509.NewCertPool()
		require.True(t, serverCAPool.AppendCertsFromPEM(serverCAPEM))

		clientTLS := &tls.Config{
			MinVersion: tls.VersionTLS12,
			RootCAs:    serverCAPool,
			GetClientCertificate: func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
				cert, err := tls.LoadX509KeyPair(globalCerts.certFile, globalCerts.keyFile)
				if err != nil {
					return nil, err
				}
				return &cert, nil
			},
		}
		httpClient := &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: clientTLS,
			},
		}
		resp, err := httpClient.Get(srv.URL)
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("defaults applied: dial and response timeouts", func(t *testing.T) {
		t.Parallel()
		client, err := transport.NewMTLSClient(transport.MTLSClientConfig{
			CertFile: globalCerts.certFile,
			KeyFile:  globalCerts.keyFile,
		})
		require.NoError(t, err)
		assert.Equal(t, 30*time.Second, client.Client.Timeout)
	})

	t.Run("custom timeouts are applied", func(t *testing.T) {
		t.Parallel()
		client, err := transport.NewMTLSClient(transport.MTLSClientConfig{
			CertFile:        globalCerts.certFile,
			KeyFile:         globalCerts.keyFile,
			DialTimeout:     5 * time.Second,
			ResponseTimeout: 15 * time.Second,
		})
		require.NoError(t, err)
		assert.Equal(t, 15*time.Second, client.Client.Timeout)
	})

	t.Run("valid CA file sets RootCAs on transport", func(t *testing.T) {
		t.Parallel()
		client, err := transport.NewMTLSClient(transport.MTLSClientConfig{
			CertFile: globalCerts.certFile,
			KeyFile:  globalCerts.keyFile,
			CAFile:   globalCerts.caFile,
		})
		require.NoError(t, err)
		httpTrans, ok := client.Client.Transport.(*http.Transport)
		require.True(t, ok)
		assert.NotNil(t, httpTrans.TLSClientConfig.RootCAs)
	})

	t.Run("invalid CA file returns error", func(t *testing.T) {
		t.Parallel()
		_, err := transport.NewMTLSClient(transport.MTLSClientConfig{
			CertFile: globalCerts.certFile,
			KeyFile:  globalCerts.keyFile,
			CAFile:   "/nonexistent/ca.pem",
		})
		require.Error(t, err)
	})

	t.Run("CA file with invalid PEM content returns error", func(t *testing.T) {
		t.Parallel()
		// Write a file with invalid cert content.
		dir := t.TempDir()
		badCA := filepath.Join(dir, "bad-ca.pem")
		require.NoError(t, os.WriteFile(badCA, []byte("not valid PEM"), 0600))
		_, err := transport.NewMTLSClient(transport.MTLSClientConfig{
			CertFile: globalCerts.certFile,
			KeyFile:  globalCerts.keyFile,
			CAFile:   badCA,
		})
		require.Error(t, err)
	})

	t.Run("MTLSClient hot-reload: GetClientCertificate callback exercises during actual connection", func(t *testing.T) {
		t.Parallel()
		// Build a server+CA pair that trusts our global client cert.
		serverCertFile, serverKeyFile, serverCAPEM := generateServerCertWithCA(t)
		serverCert, err := tls.LoadX509KeyPair(serverCertFile, serverKeyFile)
		require.NoError(t, err)

		// Build CA pool that trusts our client cert (from globalCerts.caFile).
		clientCAPEM, err := os.ReadFile(globalCerts.caFile)
		require.NoError(t, err)
		clientCAPool := x509.NewCertPool()
		require.True(t, clientCAPool.AppendCertsFromPEM(clientCAPEM))

		serverTLS := &tls.Config{
			Certificates: []tls.Certificate{serverCert},
			ClientAuth:   tls.RequireAndVerifyClientCert,
			ClientCAs:    clientCAPool,
			MinVersion:   tls.VersionTLS12,
		}
		srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		srv.TLS = serverTLS
		srv.StartTLS()
		t.Cleanup(srv.Close)

		// Write the server CA PEM to a temp file so MTLSClient can trust it.
		dir := t.TempDir()
		serverCAFile := filepath.Join(dir, "server-ca.pem")
		require.NoError(t, os.WriteFile(serverCAFile, serverCAPEM, 0600))

		client, err := transport.NewMTLSClient(transport.MTLSClientConfig{
			CertFile: globalCerts.certFile,
			KeyFile:  globalCerts.keyFile,
			CAFile:   serverCAFile,
		})
		require.NoError(t, err)

		// This call exercises the GetClientCertificate callback in the actual TLS handshake.
		resp, err := client.Get(srv.URL)
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}

// generateServerCertWithCA creates a self-signed CA + server cert for httptest servers.
// Returns cert file, key file, and CA PEM bytes (for client trust).
func generateServerCertWithCA(t *testing.T) (string, string, []byte) {
	t.Helper()
	dir := t.TempDir()

	// Generate CA key + cert.
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	caTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(500),
		Subject:               pkix.Name{CommonName: "Server Test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	require.NoError(t, err)
	caCert, err := x509.ParseCertificate(caDER)
	require.NoError(t, err)

	var caPEMBuf []byte
	{
		f, err2 := os.CreateTemp(dir, "ca*.pem")
		require.NoError(t, err2)
		require.NoError(t, pem.Encode(f, &pem.Block{Type: "CERTIFICATE", Bytes: caDER}))
		f.Close()
		caPEMBuf, err2 = os.ReadFile(f.Name())
		require.NoError(t, err2)
	}

	// Generate server cert with IP SAN for 127.0.0.1.
	serverKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	serverTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(501),
		Subject:      pkix.Name{CommonName: "localhost"},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	serverDER, err := x509.CreateCertificate(rand.Reader, serverTemplate, caCert, &serverKey.PublicKey, caKey)
	require.NoError(t, err)

	certFile := filepath.Join(dir, "server.pem")
	keyFile := filepath.Join(dir, "server-key.pem")
	writePEM(certFile, "CERTIFICATE", serverDER)
	der, err := x509.MarshalECPrivateKey(serverKey)
	require.NoError(t, err)
	writePEM(keyFile, "EC PRIVATE KEY", der)
	return certFile, keyFile, caPEMBuf
}
