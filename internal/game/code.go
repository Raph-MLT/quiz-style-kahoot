package game

import (
	"errors"
	"io"
	"strings"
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

// maxCodeAttempts : 10 collisions puis un dernier essai (R2).
const maxCodeAttempts = 11

// ErrTooManyCollisions : impossible de trouver un code libre (R2).
var ErrTooManyCollisions = errors.New("trop de collisions de code de partie")

// UniqueCode génère des codes jusqu'à en trouver un pour lequel exists renvoie false.
// Au plus maxCodeAttempts essais (R2).
func UniqueCode(r io.Reader, exists func(string) bool) (string, error) {
	for i := 0; i < maxCodeAttempts; i++ {
		code, err := NewCode(r)
		if err != nil {
			return "", err
		}
		if !exists(code) {
			return code, nil
		}
	}
	return "", ErrTooManyCollisions
}

// NormalizeCode retire les espaces autour et met en majuscules (R6).
func NormalizeCode(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }
