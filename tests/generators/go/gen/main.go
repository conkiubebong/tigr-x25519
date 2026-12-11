// Generates tests/vectors/x25519.txt with golang.org/x/crypto/curve25519 and
// crypto/ecdh. Run from tests/generators/go: go run ./gen > ../../vectors/x25519.txt
// Lines (tab separated, hex): x25519  scalar  u  result-or-"error"
// "error" is what Go returns when the result is all zero (low-order point).
// Then: base scalar pubkey (ScalarBaseMult).
package main

import (
	"crypto/ecdh"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/curve25519"
)

type rng uint64

func (r *rng) next() byte {
	*r ^= *r << 13
	*r ^= *r >> 7
	*r ^= *r << 17
	return byte(*r >> 24)
}

func (r *rng) bytes(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = r.next()
	}
	return b
}

func h(b []byte) string { return hex.EncodeToString(b) }

func mul(k, u []byte) string {
	out, err := curve25519.X25519(k, u)
	if err != nil {
		return "error"
	}
	return h(out)
}

func fromHex(s string) []byte { b, _ := hex.DecodeString(s); return b }

func main() {
	r := rng(0x0123456789abcdef)
	for i := 0; i < 60; i++ {
		k := r.bytes(32)
		u := r.bytes(32)
		fmt.Printf("x25519\t%s\t%s\t%s\n", h(k), h(u), mul(k, u))
	}
	// edge points: 0, 1, p-1, p, p+1, 2^255-1, 2^255 (top bit), low order points
	edges := []string{
		"0000000000000000000000000000000000000000000000000000000000000000",
		"0100000000000000000000000000000000000000000000000000000000000000",
		"ecffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
		"edffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
		"eeffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
		"ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff",
		"0900000000000000000000000000000000000000000000000000000000000080",
		"e0eb7a7c3b41b8ae1656e3faf19fc46ada098deb9c32b1fd866205165f49b800",
		"5f9c95bca3508c24b1d0b1559c83ef5b04445cc4581c8e86d8224eddd09f1157",
		"e0eb7a7c3b41b8ae1656e3faf19fc46ada098deb9c32b1fd866205165f49b880",
		"0000000000000000000000000000000000000000000000000000000000000080",
		"0100000000000000000000000000000000000000000000000000000000000080",
	}
	for _, e := range edges {
		for i := 0; i < 3; i++ {
			k := r.bytes(32)
			fmt.Printf("x25519\t%s\t%s\t%s\n", h(k), e, mul(k, fromHex(e)))
		}
	}
	// scalars with special bit patterns
	for _, kk := range []string{
		"0000000000000000000000000000000000000000000000000000000000000000",
		"ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff",
		"f8ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
		"0000000000000000000000000000000000000000000000000000000000000040",
		"0800000000000000000000000000000000000000000000000000000000000040",
	} {
		u := r.bytes(32)
		fmt.Printf("x25519\t%s\t%s\t%s\n", kk, h(u), mul(fromHex(kk), u))
	}
	// ECDH between two parties through crypto/ecdh
	curve := ecdh.X25519()
	for i := 0; i < 20; i++ {
		a, _ := curve.NewPrivateKey(r.bytes(32))
		b, _ := curve.NewPrivateKey(r.bytes(32))
		s, _ := a.ECDH(b.PublicKey())
		fmt.Printf("ecdh\t%s\t%s\t%s\t%s\n", h(a.Bytes()), h(b.Bytes()), h(a.PublicKey().Bytes()), h(s))
	}
	// base point
	for i := 0; i < 10; i++ {
		k := r.bytes(32)
		pub, _ := curve25519.X25519(k, curve25519.Basepoint)
		fmt.Printf("base\t%s\t%s\n", h(k), h(pub))
	}
}
