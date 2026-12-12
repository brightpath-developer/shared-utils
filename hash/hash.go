// Package hash wraps bcrypt for service passwords.
package hash

import "golang.org/x/crypto/bcrypt"

// Password hashes a password with the default cost.
func Password(p string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
}

// Check reports whether p matches the hash.
func Check(hash []byte, p string) bool {
	return bcrypt.CompareHashAndPassword(hash, []byte(p)) == nil
}
