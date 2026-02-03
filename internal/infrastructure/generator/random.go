package generator

import (
	"crypto/sha256"
	"strconv"
)

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
const size = 10

type Generator struct {
	Salt string
}

func NewGenerator(salt string) *Generator {
	return &Generator{
		Salt: salt,
	}
}

func (g *Generator) GenShort(orig string, collision int) string {
	finstr := orig + g.Salt + strconv.Itoa(collision)
	hash := sha256.Sum256([]byte(finstr))
	res := make([]byte, size)
	for i := 0; i < size; i++ {
		res[i] = alphabet[hash[i]%byte(len(alphabet))]
	}
	return string(res)
}
