package core

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Format returns a reactive string formatter with fmt.Sprintf semantics, subscribing to any *Signal[T], *Memo[T], *LinkedSignal[T], or zero-argument function returning one value. Use it with string fields such as Text.ContentFunc, ui.Button.TextFunc, ui.Badge.TextFunc, or View.LabelFunc.
//
// When no argument is reactive, the string is formatted once. Common numeric and string getters have fast paths for %d, %.2f, and %s without reflection or fmt.Sprintf.
func Format(format string, args ...any) func() string {
	if len(args) == 0 {
		s := format
		if strings.IndexByte(format, '%') >= 0 {
			s = formatArgs(format, nil)
		}
		return func() string { return s }
	}
	if len(args) == 1 {
		if fn := formatSingle(format, args[0]); fn != nil {
			return fn
		}
	}
	type argBinding struct {
		idx int
		get func() any
	}
	var bindings []argBinding
	var resolved []any
	for i, a := range args {
		get, staticVal, replaceStatic := bindFormatArg(a)
		if get != nil {
			bindings = append(bindings, argBinding{idx: i, get: get})
			continue
		}
		if replaceStatic {
			if resolved == nil {
				resolved = make([]any, len(args))
				copy(resolved, args)
			}
			resolved[i] = staticVal
		}
	}
	if len(bindings) == 0 {
		if resolved == nil {
			resolved = args
		}
		s := formatArgs(format, resolved)
		return func() string { return s }
	}
	if resolved == nil {
		resolved = make([]any, len(args))
		copy(resolved, args)
	}
	return func() string {
		for _, b := range bindings {
			resolved[b.idx] = b.get()
		}
		return formatArgs(format, resolved)
	}
}

// formatArgs calls fmt.Sprintf without a variadic signature so go vet's printf
// analyzer does not treat Format as a literal-only printf wrapper (Format
// accepts *Signal[T], *Memo[T], *LinkedSignal[T], and getter functions
// alongside format verbs).
func formatArgs(format string, args []any) string {
	return fmt.Sprintf(format, args...)
}

// splitSingleVerb splits format around a single occurrence of verb when format
// contains no other '%' directives.
func splitSingleVerb(format, verb string) (prefix, suffix string, ok bool) {
	i := strings.IndexByte(format, '%')
	if i < 0 || !strings.HasPrefix(format[i:], verb) {
		return "", "", false
	}
	rest := format[i+len(verb):]
	if strings.IndexByte(rest, '%') >= 0 {
		return "", "", false
	}
	return format[:i], rest, true
}

func formatSingle(format string, arg any) func() string {
	if prefix, suffix, ok := splitSingleVerb(format, "%d"); ok {
		switch a := arg.(type) {
		case *Signal[int]:
			if a == nil {
				s := prefix + "0" + suffix
				return func() string { return s }
			}
			return func() string { return formatIntParts(prefix, a.Get(), suffix) }
		case *Memo[int]:
			if a == nil {
				s := prefix + "0" + suffix
				return func() string { return s }
			}
			return func() string { return formatIntParts(prefix, a.Get(), suffix) }
		case *LinkedSignal[int]:
			if a == nil {
				s := prefix + "0" + suffix
				return func() string { return s }
			}
			return func() string { return formatIntParts(prefix, a.Get(), suffix) }
		case func() int:
			if a == nil {
				s := prefix + "0" + suffix
				return func() string { return s }
			}
			return func() string { return formatIntParts(prefix, a(), suffix) }
		case *Signal[int64]:
			if a == nil {
				s := prefix + "0" + suffix
				return func() string { return s }
			}
			return func() string { return formatInt64Parts(prefix, a.Get(), suffix) }
		case *Memo[int64]:
			if a == nil {
				s := prefix + "0" + suffix
				return func() string { return s }
			}
			return func() string { return formatInt64Parts(prefix, a.Get(), suffix) }
		case *LinkedSignal[int64]:
			if a == nil {
				s := prefix + "0" + suffix
				return func() string { return s }
			}
			return func() string { return formatInt64Parts(prefix, a.Get(), suffix) }
		case func() int64:
			if a == nil {
				s := prefix + "0" + suffix
				return func() string { return s }
			}
			return func() string { return formatInt64Parts(prefix, a(), suffix) }
		}
	}
	if prefix, suffix, ok := splitSingleVerb(format, "%.2f"); ok {
		switch a := arg.(type) {
		case *Signal[float64]:
			if a == nil {
				s := prefix + "0.00" + suffix
				return func() string { return s }
			}
			return func() string { return formatFloat2Parts(prefix, a.Get(), suffix) }
		case *Memo[float64]:
			if a == nil {
				s := prefix + "0.00" + suffix
				return func() string { return s }
			}
			return func() string { return formatFloat2Parts(prefix, a.Get(), suffix) }
		case *LinkedSignal[float64]:
			if a == nil {
				s := prefix + "0.00" + suffix
				return func() string { return s }
			}
			return func() string { return formatFloat2Parts(prefix, a.Get(), suffix) }
		case func() float64:
			if a == nil {
				s := prefix + "0.00" + suffix
				return func() string { return s }
			}
			return func() string { return formatFloat2Parts(prefix, a(), suffix) }
		case *Signal[float32]:
			if a == nil {
				s := prefix + "0.00" + suffix
				return func() string { return s }
			}
			return func() string { return formatFloat2Parts(prefix, float64(a.Get()), suffix) }
		case *Memo[float32]:
			if a == nil {
				s := prefix + "0.00" + suffix
				return func() string { return s }
			}
			return func() string { return formatFloat2Parts(prefix, float64(a.Get()), suffix) }
		case *LinkedSignal[float32]:
			if a == nil {
				s := prefix + "0.00" + suffix
				return func() string { return s }
			}
			return func() string { return formatFloat2Parts(prefix, float64(a.Get()), suffix) }
		case func() float32:
			if a == nil {
				s := prefix + "0.00" + suffix
				return func() string { return s }
			}
			return func() string { return formatFloat2Parts(prefix, float64(a()), suffix) }
		}
	}
	if prefix, suffix, ok := splitSingleVerb(format, "%s"); ok {
		switch a := arg.(type) {
		case *Signal[string]:
			if a == nil {
				s := prefix + suffix
				return func() string { return s }
			}
			return func() string { return formatStrParts(prefix, a.Get(), suffix) }
		case *Memo[string]:
			if a == nil {
				s := prefix + suffix
				return func() string { return s }
			}
			return func() string { return formatStrParts(prefix, a.Get(), suffix) }
		case *LinkedSignal[string]:
			if a == nil {
				s := prefix + suffix
				return func() string { return s }
			}
			return func() string { return formatStrParts(prefix, a.Get(), suffix) }
		case func() string:
			if a == nil {
				s := prefix + suffix
				return func() string { return s }
			}
			return func() string { return formatStrParts(prefix, a(), suffix) }
		}
	}
	return nil
}

func formatIntParts(prefix string, n int, suffix string) string {
	s := strconv.Itoa(n)
	if prefix == "" && suffix == "" {
		return s
	}
	return prefix + s + suffix
}

func formatInt64Parts(prefix string, n int64, suffix string) string {
	s := strconv.FormatInt(n, 10)
	if prefix == "" && suffix == "" {
		return s
	}
	return prefix + s + suffix
}

func formatFloat2Parts(prefix string, f float64, suffix string) string {
	s := strconv.FormatFloat(f, 'f', 2, 64)
	if prefix == "" && suffix == "" {
		return s
	}
	return prefix + s + suffix
}

func formatStrParts(prefix, s, suffix string) string {
	if prefix == "" && suffix == "" {
		return s
	}
	return prefix + s + suffix
}

func bindFormatArg(a any) (get func() any, staticVal any, replaceStatic bool) {
	switch v := a.(type) {
	case reactiveAny:
		if v == nil {
			return nil, nil, false
		}
		return v.getAny, nil, false
	case func() string:
		if v == nil {
			return nil, "", true
		}
		return func() any { return v() }, nil, false
	case func() int:
		if v == nil {
			return nil, 0, true
		}
		return func() any { return v() }, nil, false
	case func() int64:
		if v == nil {
			return nil, int64(0), true
		}
		return func() any { return v() }, nil, false
	case func() uint:
		if v == nil {
			return nil, uint(0), true
		}
		return func() any { return v() }, nil, false
	case func() uint64:
		if v == nil {
			return nil, uint64(0), true
		}
		return func() any { return v() }, nil, false
	case func() float64:
		if v == nil {
			return nil, float64(0), true
		}
		return func() any { return v() }, nil, false
	case func() float32:
		if v == nil {
			return nil, float32(0), true
		}
		return func() any { return v() }, nil, false
	case func() bool:
		if v == nil {
			return nil, false, true
		}
		return func() any { return v() }, nil, false
	case func() any:
		if v == nil {
			return nil, nil, true
		}
		return v, nil, false
	}
	// Named functions and getters returning other types use the same nil and subscription semantics.
	if fn := reflect.ValueOf(a); fn.Kind() == reflect.Func && fn.Type().NumIn() == 0 && fn.Type().NumOut() == 1 {
		if fn.IsNil() {
			return nil, reflect.Zero(fn.Type().Out(0)).Interface(), true
		}
		return func() any { return fn.Call(nil)[0].Interface() }, nil, false
	}
	return nil, nil, false
}
