package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"slices"
	"strconv"
	"strings"
)

// tailwindWords and glassWords are the words in NSGo's names that lead to Tailwind classes and to glass. TestStyleUseNamesTracked holds them to what the framework's components use.
var (
	tailwindWords = []string{"Class", "StyleSheet", "Tailwind"}
	glassWords    = []string{"Glass", "ScrollView", "SplitView", "Toast", "Toaster", "FloatingConversation"}
)

// tailwindComponents are ui's components that set classes of their own, the last two by the FormSections they hold.
var tailwindComponents = []string{"FormSection", "Settings", "SettingsDialog"}

// fileUsesTailwind reports whether Go source data may use Tailwind classes. Every part of a component has a field for its classes (PopupClass, ItemClass), so any name with the word counts.
func fileUsesTailwind(data []byte) bool {
	return fileUsesName(data, slices.Concat(tailwindWords, tailwindComponents), func(name string, qualified bool) bool {
		return hasWord(name, tailwindWords) || qualified && slices.Contains(tailwindComponents, name)
	})
}

// fileUsesGlass reports whether Go source data may use glass: a style's glass fields and the ones that turn it on, such as the chat composer's Glass, or a name of NSGo's packages with one of glassWords.
func fileUsesGlass(data []byte) bool {
	return fileUsesName(data, glassWords, func(name string, qualified bool) bool {
		switch name {
		case "Glass", "GlassEffect", "GlassInteractive":
			return true
		}
		return qualified && hasWord(name, glassWords)
	})
}

// fileUsesName reports whether used holds for a name Go source data uses: a selector's, a composite literal key's, or any identifier in a file with a dot import of an NSGo package. qualified says the name is one of an NSGo package's, icons aside. Comments, strings and purego's Objective-C classes (objc.GetClass) do not count, and a file that does not parse uses everything. Files without any of words are not parsed.
func fileUsesName(data []byte, words []string, used func(name string, qualified bool) bool) bool {
	if !containsAnyWord(data, words) {
		return false
	}
	f, err := parser.ParseFile(token.NewFileSet(), "", data, parser.SkipObjectResolution)
	if err != nil {
		return true
	}
	imported := map[string]bool{}
	dot := false
	objc := ""
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			return true
		}
		name := path.Base(p)
		if imp.Name != nil {
			name = imp.Name.Name
		}
		switch {
		case p == puregoObjC:
			objc = name
		case strings.HasPrefix(p, nsgoModule+"/icons"):
		case p == nsgoModule || strings.HasPrefix(p, nsgoModule+"/"):
			dot = dot || name == "."
			imported[name] = true
		}
	}
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		if found {
			return false
		}
		switch n := n.(type) {
		case *ast.SelectorExpr:
			x, ok := n.X.(*ast.Ident)
			found = !(ok && x.Name == objc) && used(n.Sel.Name, ok && imported[x.Name])
		case *ast.KeyValueExpr:
			if key, ok := n.Key.(*ast.Ident); ok {
				found = used(key.Name, false)
			}
		case *ast.Ident:
			found = dot && used(n.Name, true)
		}
		return !found
	})
	return found
}

// puregoObjC is the package native code reaches Objective-C classes through.
const puregoObjC = "github.com/ebitengine/purego/objc"

func containsAnyWord(data []byte, words []string) bool {
	for _, w := range words {
		if bytes.Contains(data, []byte(w)) {
			return true
		}
	}
	return false
}

// hasWord reports whether name holds one of words, or its plural, as a whole camel-case word: PopupClass, ClassFunc and JoinClasses hold Class, Classic and Classify do not.
func hasWord(name string, words []string) bool {
	for _, w := range words {
		for rest := name; ; {
			_, after, ok := strings.Cut(rest, w)
			if !ok {
				break
			}
			for _, plural := range []string{"", "s", "es"} {
				if tail, ok := strings.CutPrefix(after, plural); ok && (tail == "" || tail[0] < 'a' || tail[0] > 'z') {
					return true
				}
			}
			rest = after
		}
	}
	return false
}
