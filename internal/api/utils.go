package api

import (
	"crypto/rand"
	"encoding/hex"
)

// generateID creates a random 16-character hex ID
func generateID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// derefInt safely dereferences a *int for SQL nullable args.
func derefInt(p *int) interface{} {
	if p == nil {
		return nil
	}
	return *p
}
