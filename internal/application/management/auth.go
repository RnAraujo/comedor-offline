package management

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"errors"
	"strings"

	"edu.unap.comedor/internal/domain/entities"
)

const accessKeyRounds = 120000

var ErrInvalidCredentials = errors.New("usuario o clave incorrectos")

// GenerateAccessKey returns a one-time displayable random access key.
func GenerateAccessKey() (string, error) {
	raw := make([]byte, 12)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw), nil
}

func hashAccessKey(key string) ([]byte, []byte, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, nil, err
	}
	return salt, pbkdf2SHA256([]byte(key), salt, accessKeyRounds, 32), nil
}

func pbkdf2SHA256(password, salt []byte, rounds, keyLength int) []byte {
	key := make([]byte, 0, keyLength)
	for block := uint32(1); len(key) < keyLength; block++ {
		mac := hmac.New(sha256.New, password)
		_, _ = mac.Write(salt)
		_, _ = mac.Write([]byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)})
		u := mac.Sum(nil)
		result := append([]byte(nil), u...)
		for i := 1; i < rounds; i++ {
			mac = hmac.New(sha256.New, password)
			_, _ = mac.Write(u)
			u = mac.Sum(nil)
			for j := range result {
				result[j] ^= u[j]
			}
		}
		key = append(key, result...)
	}
	return key[:keyLength]
}

// AuthenticateOperator validates an access key and returns an active staff account.
func (s *Service) AuthenticateOperator(ctx context.Context, username, accessKey string) (entities.Operator, error) {
	operator, err := s.operators.FindByUsername(ctx, strings.TrimSpace(username))
	if err != nil || !operator.Active || len(operator.CredentialSalt) == 0 || len(operator.CredentialHash) == 0 {
		return entities.Operator{}, ErrInvalidCredentials
	}
	actual := pbkdf2SHA256([]byte(accessKey), operator.CredentialSalt, accessKeyRounds, len(operator.CredentialHash))
	if subtle.ConstantTimeCompare(actual, operator.CredentialHash) != 1 {
		return entities.Operator{}, ErrInvalidCredentials
	}
	return operator, nil
}
