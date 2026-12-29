//go:build !windows

package app

func ataRaisePriority() bool { return true }
