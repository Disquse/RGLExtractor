package main

import (
	"fmt"
	"os"
)

func main() {
	params := parseParams()
	if params == nil {
		return
	}

	var err error

	switch params.cmdType {
	case cmdDecryptTitles:
		err = decryptTitles(params)
	case cmdExtractLauncher:
		err = extractLauncher(params)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
