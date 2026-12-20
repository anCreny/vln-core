package id

import "crypto/rand"

func GenerateID() string {
	return rand.Text()
}
