package uni

import (
	nt "github.com/takanoriyanagitani/go-normalize-txt"
	unorm "golang.org/x/text/unicode/norm"
)

type Form struct{ unorm.Form }

func (f Form) AsNormalizer() nt.Normalizer {
	return f.Form.Bytes
}

//nolint:gochecknoglobals
var FormDefault Form = Form{Form: unorm.NFKC}
