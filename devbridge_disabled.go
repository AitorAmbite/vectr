//go:build !devbridge

package main

import "vectr/services"

func maybeRunDevBridge(_ *services.APIService) bool {
	return false
}
