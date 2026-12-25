package main

import (
	"kyopro/lib"
	"os"
)

func main() {
	fastin := lib.NewScanner(os.Stdin)
	fastout := lib.NewWriter(os.Stdout)
	defer fastout.Flush()

	fastin.Int()
}
