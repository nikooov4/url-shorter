package shortkey

import (
	"context"
	"crypto/rand"
	"encoding/binary"
)

type Generator struct{}

func New() *Generator {
	return &Generator{}
}

func (g *Generator) NewKey(ctx context.Context) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}
	buf := make([]byte, 8)
	_, err := rand.Read(buf)
	if err != nil {
		return "", err
	}

	n := binary.BigEndian.Uint64(buf)
	return encodeBase62(n), nil

}

func encodeBase62(n uint64) string {
	const chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

	if n == 0 {
		return string(chars[0])
	}
	var result []byte
	for n > 0 {
		rem := n % 62
		result = append(result, chars[rem])
		n = n / 62
	}
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return string(result)
}
