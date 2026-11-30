package game

import (
	"errors"
	"io"
)

// codeAlphabet : chiffres et majuscules, sans 0 O 1 I L (R1).
const codeAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

// codeLength : longueur d'un code de partie (R1).
const codeLength = 6

// NewCode lit codeLength octets dans r et transforme chacun en un caractère de codeAlphabet (R1).
func NewCode(r io.Reader) (string, error) {
	buf := make([]byte, codeLength)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	for i, b := range buf {
		buf[i] = codeAlphabet[int(b)%len(codeAlphabet)]
	}
	return string(buf), nil
}

// ErrTooManyCollisions : stub.
var ErrTooManyCollisions = errors.New("stub")

// UniqueCode : stub, sera écrit à l'étape VERT.
func UniqueCode(r io.Reader, exists func(string) bool) (string, error) {
	return "", nil
}
