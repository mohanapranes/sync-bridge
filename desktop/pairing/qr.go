package pairing

import (
	"fmt"
	"os"

	qrcode "github.com/skip2/go-qrcode"
)

// PrintQR prints the QR code for the given data to stdout.
func PrintQR(data string) error {
	q, err := qrcode.New(data, qrcode.Medium)
	if err != nil {
		return err
	}
	art := q.ToString(false)
	fmt.Fprintln(os.Stdout, art)
	return nil
}
