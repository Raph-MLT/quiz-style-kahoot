package game

import "io"

// codeAlphabet : chiffres et majuscules, sans 0 O 1 I L (R1).
const codeAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

// NewCode lit 6 octets dans r et transforme chacun en un caractère de codeAlphabet (R1).
func NewCode(r io.Reader) (string, error) {
	buf := make([]byte, 6)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	for i, b := range buf {
		buf[i] = codeAlphabet[int(b)%len(codeAlphabet)]
	}
	return string(buf), nil
}
