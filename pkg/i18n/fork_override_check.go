package i18n

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
)

// forkOverrideVerbMismatches names the fork's overrides of upstream strings whose
// %-verbs differ from the upstream text. Another language's translation still
// holds the upstream text, which is formatted with the override's arguments, so
// a difference breaks it. Filled by forkEnglishTranslationSet; the test checks it.
var forkOverrideVerbMismatches []string

var printfVerb = regexp.MustCompile(`%[-+# 0-9.*]*[a-zA-Z]`)

// printfVerbs lists the verbs of a format string in order, leaving out %%.
func printfVerbs(format string) []string {
	return printfVerb.FindAllString(strings.ReplaceAll(format, "%%", ""), -1)
}

// overrideVerbMismatches compares every string field of after with the one of
// before. A field that before has and that changed must keep its verbs.
func overrideVerbMismatches(before, after any) []string {
	var mismatches []string
	var walk func(name string, b, a reflect.Value)
	walk = func(name string, b, a reflect.Value) {
		switch b.Kind() {
		case reflect.Struct:
			for i := range b.NumField() {
				walk(name+"."+b.Type().Field(i).Name, b.Field(i), a.Field(i))
			}
		case reflect.String:
			upstream, fork := b.String(), a.String()
			if upstream != "" && upstream != fork && !slices.Equal(printfVerbs(upstream), printfVerbs(fork)) {
				mismatches = append(mismatches, name)
			}
		}
	}
	walk("", reflect.ValueOf(before).Elem(), reflect.ValueOf(after).Elem())
	return mismatches
}
