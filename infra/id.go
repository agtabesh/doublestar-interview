package infra

import (
	"crypto/rand"

	"github.com/oklog/ulid/v2"
)

type IDGen interface {
	New() string
}

type ulidGen struct{}

func NewIDGen() IDGen {
	return &ulidGen{}
}

func (g *ulidGen) New() string {
	id, err := ulid.New(ulid.Now(), ulid.Monotonic(rand.Reader, 0))
	if err != nil {
		panic(err)
	}
	return id.String()
}
