// Package tls provides TLS configuration for eryph clients.
package tls

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
)

// Config holds TLS configuration options for eryph clients.
// This configuration applies to both OAuth2 token requests and API calls.
type Config struct {
	// CA certificate for self-signed certificates (eryph-zero)
	CAFile string
	CACert *x509.Certificate

	// Verification options
	InsecureSkipVerify bool
	SkipHostnameVerify bool


	// Server name for SNI (optional)
	ServerName string
}

// ToGoTLSConfig converts the eryph TLS config to Go's tls.Config.
func (c *Config) ToGoTLSConfig() (*tls.Config, error) {
	config := &tls.Config{
		InsecureSkipVerify: c.InsecureSkipVerify,
		ServerName:         c.ServerName,
	}

	// Handle hostname verification separately from cert verification
	if c.SkipHostnameVerify {
		config.InsecureSkipVerify = true
	}

	// Set up CA certificate pool
	if c.CAFile != "" || c.CACert != nil {
		caCertPool := x509.NewCertPool()

		if c.CAFile != "" {
			caCertPEM, err := os.ReadFile(c.CAFile)
			if err != nil {
				return nil, fmt.Errorf("failed to read CA certificate file %s: %w", c.CAFile, err)
			}
			if !caCertPool.AppendCertsFromPEM(caCertPEM) {
				return nil, fmt.Errorf("failed to parse CA certificate from file %s", c.CAFile)
			}
		}

		if c.CACert != nil {
			caCertPool.AddCert(c.CACert)
		}

		config.RootCAs = caCertPool
	}


	return config, nil
}

// Clone creates a deep copy of the TLS configuration.
func (c *Config) Clone() *Config {
	if c == nil {
		return nil
	}
	return &Config{
		CAFile:             c.CAFile,
		CACert:             c.CACert, // x509.Certificate is immutable
		InsecureSkipVerify: c.InsecureSkipVerify,
		SkipHostnameVerify: c.SkipHostnameVerify,
		ServerName:         c.ServerName,
	}
}

// NewInsecureConfig creates a TLS config that skips all verification.
// This is useful for development with eryph-zero self-signed certificates.
func NewInsecureConfig() *Config {
	return &Config{
		InsecureSkipVerify: true,
		SkipHostnameVerify: true,
	}
}

// NewConfigWithCA creates a TLS config that uses a specific CA certificate.
// This is useful for eryph-zero with custom CA certificates.
func NewConfigWithCA(caFile string) *Config {
	return &Config{
		CAFile: caFile,
	}
}

// NewConfigWithCACert creates a TLS config with an in-memory CA certificate.
func NewConfigWithCACert(caCert *x509.Certificate) *Config {
	return &Config{
		CACert: caCert,
	}
}