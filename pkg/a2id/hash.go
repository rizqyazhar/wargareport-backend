package a2id

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/rizqyazhar/wargareport-backend/internal/apierror"
	"golang.org/x/crypto/argon2"
)

type HashConfig struct {
	threads uint8
	time    uint32
	memory  uint32
	keyLen  uint32
	saltLen uint32
}

func NewHashConfig(threads uint8, time, memory, keyLen, saltLen uint32) *HashConfig {
	return &HashConfig{
		threads: threads,
		time:    time,
		memory:  memory,
		keyLen:  keyLen,
		saltLen: saltLen,
	}
}

func NewRecommendedHashConfig() *HashConfig {
	return &HashConfig{
		threads: 1,
		time:    2,
		memory:  65536,
		keyLen:  32,
		saltLen: 16,
	}
}

func (h *HashConfig) GenHash(pwd string) string {
	salt := h.genSalt()
	hash := argon2.IDKey([]byte(pwd), salt, h.time, h.memory, h.threads, h.keyLen)

	base64Salt := base64.RawStdEncoding.EncodeToString(salt)
	base64Hash := base64.RawStdEncoding.EncodeToString(hash)

	version := argon2.Version
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", version, h.memory, h.time, h.threads, base64Salt, base64Hash)
}

func (h *HashConfig) genSalt() []byte {
	salt := make([]byte, h.saltLen)
	rand.Read(salt)
	return salt
}

func (h *HashConfig) CompareHashAndPassword(hashedPwd string, password string) error {
	slHash := strings.Split(hashedPwd, "$")
	if len(slHash) != 6 {
		return apierror.ErrInvalidFormat
	}
	if slHash[1] != "argon2id" {
		return apierror.ErrWrongAlgorithm
	}
	if slHash[2] != fmt.Sprintf("v=%d", argon2.Version) {
    return apierror.ErrMismatchedVersion
	}
	if _, err := fmt.Sscanf(slHash[3], "m=%d,t=%d,p=%d", &h.memory, &h.time, &h.threads); err != nil {
		return apierror.ErrInvalidConfig
	}

	salt, err := base64.RawStdEncoding.DecodeString(slHash[4])
	if err != nil {
		return apierror.ErrInvalidEncoding
	}
	hash, err := base64.RawStdEncoding.DecodeString(slHash[5])
	if err != nil {
		return apierror.ErrInvalidEncoding
	}

	newPwdHash := argon2.IDKey([]byte(password), salt, h.time, h.memory, h.threads, uint32(len(hash)))
	if subtle.ConstantTimeCompare(hash, newPwdHash) == 0 {
		return apierror.ErrMismatchedHash
	}
	return nil
}