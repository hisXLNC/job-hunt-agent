package engine

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"fmt"
	"math/big"
	"net"
	"strings"
	"time"
)

// PhoneCert is what this computer shows a phone to encrypt the connection
// between them. No authority vouches for a computer in somebody's home, so
// the phone asks once whether to go on; after that it knows this one. It is
// no authority itself: it can't be used to pass for any other site.
type PhoneCert struct {
	Cert  string `json:"cert"`
	Key   string `json:"key"` // locked in the data file like every key (store/secrets.go)
	Until int64  `json:"until"`
}

const phoneCertKey = "phonecert"

// Phones turn away certificates that last longer than 825 days.
const phoneCertFor = 800 * 24 * time.Hour

// PhoneCert returns this computer's certificate, making one the first time
// and when the last is about to run out.
func (e *Engine) PhoneCert() (*tls.Certificate, error) {
	var pc PhoneCert
	e.S.Get(phoneCertKey, &pc)
	if pc.Key != "" && time.Unix(pc.Until, 0).Sub(e.Now()) > 30*24*time.Hour {
		if c, err := pc.open(); err == nil {
			return c, nil
		}
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return nil, err
	}
	now := e.Now()
	t := &x509.Certificate{
		SerialNumber: serial, Subject: pkix.Name{CommonName: "Job Hunt on " + e.Computer()},
		NotBefore: now.Add(-24 * time.Hour), NotAfter: now.Add(phoneCertFor),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true, IsCA: false,
		DNSNames: []string{computerSlug(e.Computer()) + ".local"},
	}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() && !n.IP.IsLinkLocalUnicast() {
			t.IPAddresses = append(t.IPAddresses, n.IP)
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, t, t, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	raw, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, err
	}
	pc = PhoneCert{Cert: base64.StdEncoding.EncodeToString(der), Key: base64.StdEncoding.EncodeToString(raw), Until: t.NotAfter.Unix()}
	if err := e.S.Set(phoneCertKey, pc); err != nil {
		return nil, err
	}
	return pc.open()
}

func (pc PhoneCert) open() (*tls.Certificate, error) {
	der, err := base64.StdEncoding.DecodeString(pc.Cert)
	if err != nil {
		return nil, err
	}
	raw, err := base64.StdEncoding.DecodeString(pc.Key)
	if err != nil {
		return nil, err
	}
	key, err := x509.ParsePKCS8PrivateKey(raw)
	if err != nil {
		return nil, err
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	return &tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, nil
}

// Fingerprint is how the start of a certificate's fingerprint reads on a phone.
func Fingerprint(c *tls.Certificate) string {
	sum := sha256.Sum256(c.Certificate[0])
	return strings.ReplaceAll(fmt.Sprintf("% X", sum[:8]), "  ", " ")
}
