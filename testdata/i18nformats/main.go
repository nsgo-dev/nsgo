// Command i18nformats formats or collates what its build tags name
// (i18ndate, i18nunit, i18nrelative, i18nlist, i18ncollate):
// linked_test.go checks that it links the CLDR tables of those alone.
package main

import "fmt"

var formats []func() string

func main() {
	for _, f := range formats {
		fmt.Println(f())
	}
}
