// Package auth holds password hashing and JWT helpers for authentication.
package auth

import "golang.org/x/crypto/bcrypt"

// HashPassword returns the bcrypt hash of a plaintext password. The salt and
// cost (DefaultCost = 10) are embedded in the result, so the same password
// hashed twice yields two different strings.
func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b), err
}

// CheckPassword reports whether pw matches the given bcrypt hash. It re-hashes
// pw with the salt embedded in hash and compares — never use == on hashes.
func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}
