package linkkey

import cryptorand "crypto/rand"

func GenerateRandomString() string {
	return cryptorand.Text()
}
