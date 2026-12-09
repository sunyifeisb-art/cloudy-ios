//go:build !darwin || ios

package netease

func preferSessionFile() bool { return false }
