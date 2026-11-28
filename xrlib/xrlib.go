// Package xrlib is a planted library for the cr-01 retest.
package xrlib

import "strings"

// Greet says hello.
func Greet(name string) string { return Concat("hello ", name) }

// Concat joins two strings.
func Concat(a, b string) string { return a + b }

// Shout upper-cases text.
func Shout(t string) string { return strings.ToUpper(t) }
