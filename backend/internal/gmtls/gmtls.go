// Package gmtls provides 国密 TLS (TLCP / GB-T 38636) for the management web,
// in pure Go via gotlcp + gmsm — no CGO, runs anywhere.
//
// TLCP requires a *dual* SM2 certificate: a signing cert and an encryption cert.
// This package auto-generates a self-signed SM2 dual cert on first run (for dev),
// and serves the API over the TLCP protocol with SM2/SM3/SM4 cipher suites.
//
// PRODUCTION: instead of self-signed certs, drop CA-issued SM2 sign/enc certs
// into the cert dir, or front the (plain-HTTP) backend with a Tongsuo nginx
// TLCP terminator — see deploy/nginx-tongsuo.conf.
package gmtls

import (
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"

	"gitee.com/Trisia/gotlcp/tlcp"
	"github.com/emmansun/gmsm/sm2"
	"github.com/emmansun/gmsm/smx509"
)

// Listener returns a net.Listener speaking TLCP, generating the SM2 dual cert
// in dir if absent.
func Listener(addr, dir string) (net.Listener, error) {
	sign, enc, err := ensureDualCert(dir)
	if err != nil {
		return nil, err
	}
	cfg := &tlcp.Config{
		Certificates: []tlcp.Certificate{sign, enc}, // [0]=签名证书 [1]=加密证书
		Time:         time.Now,
	}
	return tlcp.Listen("tcp", addr, cfg)
}

// ensureDualCert loads (or creates) the SM2 sign + enc certs from dir.
func ensureDualCert(dir string) (sign, enc tlcp.Certificate, err error) {
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	paths := map[string]string{
		"sign.crt": filepath.Join(dir, "sm2_sign.crt"),
		"sign.key": filepath.Join(dir, "sm2_sign.key"),
		"enc.crt":  filepath.Join(dir, "sm2_enc.crt"),
		"enc.key":  filepath.Join(dir, "sm2_enc.key"),
	}
	if !exists(paths["sign.crt"]) {
		if err = genCert(paths["sign.crt"], paths["sign.key"], "烛龙 IPSEC Mgmt Sign",
			x509.KeyUsageDigitalSignature|x509.KeyUsageCertSign|x509.KeyUsageCRLSign, true); err != nil {
			return
		}
	}
	if !exists(paths["enc.crt"]) {
		if err = genCert(paths["enc.crt"], paths["enc.key"], "烛龙 IPSEC Mgmt Enc",
			x509.KeyUsageKeyEncipherment|x509.KeyUsageDataEncipherment|x509.KeyUsageKeyAgreement, false); err != nil {
			return
		}
	}
	if sign, err = tlcp.LoadX509KeyPair(paths["sign.crt"], paths["sign.key"]); err != nil {
		return
	}
	enc, err = tlcp.LoadX509KeyPair(paths["enc.crt"], paths["enc.key"])
	return
}

// genCert writes a self-signed SM2 cert + PKCS#8 key to disk.
func genCert(certPath, keyPath, cn string, usage x509.KeyUsage, isCA bool) error {
	key, err := sm2.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: cn, Organization: []string{"烛龙"}, Country: []string{"CN"}},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(10, 0, 0),
		KeyUsage:              usage,
		BasicConstraintsValid: true,
		IsCA:                  isCA,
		DNSNames:              []string{"localhost"},
		IPAddresses:           []net.IP{net.IPv4(127, 0, 0, 1)},
	}
	der, err := smx509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return err
	}
	keyDER, err := smx509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return err
	}
	if err := writePEM(certPath, "CERTIFICATE", der, 0o644); err != nil {
		return err
	}
	return writePEM(keyPath, "PRIVATE KEY", keyDER, 0o600)
}

func writePEM(path, typ string, der []byte, mode os.FileMode) error {
	b := pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der})
	return os.WriteFile(path, b, mode)
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func describe(dir string) string {
	return fmt.Sprintf("SM2 双证书目录 %s（sm2_sign.* 签名 / sm2_enc.* 加密）", dir)
}

// Describe returns a human string for logging.
func Describe(dir string) string { return describe(dir) }
