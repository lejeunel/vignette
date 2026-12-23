package fake

import (
	tk "github.com/lejeunel/vignette/entities/token"
)

type Tokenizer struct {
	Hashed        string
	GenerateToken string
	FailVerify    bool
}

func (t *Tokenizer) Hash(token string) []byte {
	return []byte(token)
}

func (t Tokenizer) Generate() (*tk.Token, error) {
	return &tk.Token{Value: t.GenerateToken, Hash: []byte(t.GenerateToken)}, nil
}

func (t *Tokenizer) Verify(token string, hash []byte) bool {
	t.Hashed = token
	if t.FailVerify {
		return false
	}
	return true
}
