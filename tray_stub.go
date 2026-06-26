//go:build !windows

package main

import "context"

func startTray(_ func() context.Context) {}
