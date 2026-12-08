//go:build !linux || !links_drop

package main

func runDrop([]string) (bool, int) { return false, 0 }
