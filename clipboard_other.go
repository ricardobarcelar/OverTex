//go:build !linux || !desktop

package main

// clipboardImage: fora do Linux o WebView entrega a imagem colada ao JS (S23).
func clipboardImage() []byte { return nil }
