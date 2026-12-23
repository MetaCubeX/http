//go:build go1.25 && !go1.27

// testing/synctest requires synchronous timer channels even for a go 1.20 module.
//go:debug asynctimerchan=0

package httpcommon
