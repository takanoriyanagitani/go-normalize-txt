package main

import (
	"context"
	"log"

	nt "github.com/takanoriyanagitani/go-normalize-txt"
	nx "github.com/takanoriyanagitani/go-normalize-txt/normalizer/xtxt"
)

//nolint:gochecknoglobals
var form nx.Form = nx.FormDefault

//nolint:gochecknoglobals
var norm nt.Normalizer = form.AsNormalizer()

func sub(ctx context.Context) error {
	return norm.StdinToStdout(ctx)
}

func main() {
	err := sub(context.Background())
	if nil != err {
		log.Printf("%v\n", err)
	}
}
