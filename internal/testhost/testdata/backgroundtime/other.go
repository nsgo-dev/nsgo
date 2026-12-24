//go:build !ios

package main

func allowNotifications(done func(bool)) { done(false) }

func delivered(func(string)) {}

func remaining() string { return "unlimited" }
