package config

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"log"
)

const (
	NoteID       = "NoteID"
	SessionToken = "SessionToken"
	EditID       = "EditID"
)

var (
	OperatorPrivateKey *rsa.PrivateKey
	OperatorPublicKey  *rsa.PublicKey
	AgentPrivateKey    *rsa.PrivateKey
	AgentPublicKey     *rsa.PublicKey
)

const (
	rawOperatorPrivateKey = ``
	rawOperatorPublicKey  = ``
	rawAgentPrivateKey    = ``
	rawAgentPublicKey     = ``
)

func init() {
	var err error

	OperatorPrivateKey, err = parsePrivateKey(rawAgentPrivateKey)
	if err != nil {
		log.Fatalf("Operator Private Key initialization failed")
	}
	OperatorPublicKey, err = parsePublicKey(rawAgentPublicKey)
	if err != nil {
		log.Fatalf("Operator Public Key initialization failed")
	}
	AgentPrivateKey, err = parsePrivateKey(rawAgentPrivateKey)
	if err != nil {
		log.Fatalf("Agent Private Key initialization failed")
	}
	AgentPublicKey, err = parsePublicKey(rawAgentPublicKey)
	if err != nil {
		log.Fatalf("Agent Public Key initialization failed")
	}
}

func parsePrivateKey(pemStr string) (*rsa.PrivateKey, error) {

	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, log.New(log.Writer(), "Failed to parse PEM block (private)", 0).Writer().(error)
	}

	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}

	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	return key.(*rsa.PrivateKey), nil
}

func parsePublicKey(pemStr string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, log.New(log.Writer(), "Failed to parse PEM block (public)", 0).Writer().(error)
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	return pub.(*rsa.PublicKey), nil

}
