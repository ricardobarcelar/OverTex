//go:build !linux || !desktop

package main

// enableSpellcheck: no Windows o WebView2 já corrige sozinho (S18).
func enableSpellcheck() {}
