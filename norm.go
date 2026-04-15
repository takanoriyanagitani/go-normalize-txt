package normalize

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
)

type Normalizer func(original []byte) (normalized []byte)

func (n Normalizer) ReaderToWriter(
	ctx context.Context,
	rdr io.Reader,
	wtr io.Writer,
) error {
	var scanner *bufio.Scanner = bufio.NewScanner(rdr)

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		var line []byte = scanner.Bytes()
		var normalized []byte = n(line)
		_, err := wtr.Write(normalized)
		if nil != err {
			return err
		}

		_, err = wtr.Write([]byte("\n"))
		if nil != err {
			return err
		}
	}

	return nil
}

func (n Normalizer) StdinToStdout(ctx context.Context) error {
	var bwtr *bufio.Writer = bufio.NewWriter(os.Stdout)
	return errors.Join(
		n.ReaderToWriter(
			ctx,
			os.Stdin,
			bwtr,
		),
		bwtr.Flush(),
	)
}
