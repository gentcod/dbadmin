package utils

import (
	"crypto/rand"
	"math/big"
)

const (
	lowerChars   = "abcdefghijklmnopqrstuvwxyz"
	upperChars   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digitChars   = "0123456789"
	specialChars = "!@#$%^&*()-_=+"
	characters   = lowerChars + upperChars + digitChars + specialChars
)

// RandomInt generates a cryptographically secure random integer between min and max (inclusive).
func RandomInt(min, max int64) int64 {
	if max <= min {
		return min
	}
	n, err := rand.Int(rand.Reader, big.NewInt(max-min+1))
	if err != nil {
		return min
	}
	return min + n.Int64()
}

// GenerateRandomChars generates a cryptographically random string of the given length.
func GenerateRandomChars(length int) string {
	if length <= 0 {
		return ""
	}
	res := make([]byte, length)
	maxIdx := int64(len(characters) - 1)
	for i := range length {
		res[i] = characters[RandomInt(0, maxIdx)]
	}
	return string(res)
}

// GenerateRandomPassword generates a strong 16-character password guaranteed to include
// lowercase, uppercase, digit, and special characters.
func GenerateRandomPassword() string {
	const length = 16
	buf := make([]byte, length)

	// Guarantee at least one character from each class for strict password policies (e.g. MySQL validate_password)
	buf[0] = lowerChars[RandomInt(0, int64(len(lowerChars)-1))]
	buf[1] = upperChars[RandomInt(0, int64(len(upperChars)-1))]
	buf[2] = digitChars[RandomInt(0, int64(len(digitChars)-1))]
	buf[3] = specialChars[RandomInt(0, int64(len(specialChars)-1))]

	maxIdx := int64(len(characters) - 1)
	for i := 4; i < length; i++ {
		buf[i] = characters[RandomInt(0, maxIdx)]
	}

	// Fisher-Yates shuffle using crypto/rand
	for i := length - 1; i > 0; i-- {
		j := RandomInt(0, int64(i))
		buf[i], buf[j] = buf[j], buf[i]
	}

	return string(buf)
}
