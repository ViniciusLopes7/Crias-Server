//go:build hub_native

package main

import "errors"

const legacyUsage = ""

func legacyCommand(string, []string) error {
	return errors.New("imagem legada indisponível nesta distribuição")
}
