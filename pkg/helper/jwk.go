package helper

import (
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"

	"github.com/golang-jwt/jwt"
)

// Struct for parsing JWKS response
type JWKS struct {
	Keys []JWK `json:"keys"`
}

type JWK struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// Parse token with MapClaims
func VerifyJWT(tokenString, jwksURL string) (*jwt.Token, error) {
	keyFunc := func(token *jwt.Token) (interface{}, error) {
		// Make sure the token uses RS256
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		kid, ok := token.Header["kid"].(string)
		if !ok {
			return nil, errors.New("token missing kid header")
		}

		key, err := getRSAPublicKey(jwksURL, kid)
		if err != nil {
			return nil, err
		}

		return key, nil
	}

	return jwt.ParseWithClaims(tokenString, jwt.MapClaims{}, keyFunc)
}

// Fetch RSA public key from JWKS
func getRSAPublicKey(jwksURL, kid string) (*rsa.PublicKey, error) {
	resp, err := http.Get(jwksURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var jwks JWKS
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return nil, err
	}

	for _, key := range jwks.Keys {
		if key.Kid == kid {
			// Decode modulus and exponent
			nBytes, err := base64.RawURLEncoding.DecodeString(key.N)
			if err != nil {
				return nil, err
			}
			eBytes, err := base64.RawURLEncoding.DecodeString(key.E)
			if err != nil {
				return nil, err
			}

			n := new(big.Int).SetBytes(nBytes)

			// Usually exponent is small and fixed to 65537
			e := 0
			for _, b := range eBytes {
				e = e<<8 + int(b)
			}

			pubKey := &rsa.PublicKey{N: n, E: e}
			return pubKey, nil
		}
	}

	return nil, errors.New("unable to find matching key")
}
