package tailwind

import (
	"slices"
	"testing"
)

func TestUnknownClasses(t *testing.T) {
	valid := []string{
		"flex flex-col items-center justify-between gap-4 p-4 px-2 mt-auto w-1/2 h-12",
		"bg-white text-lg font-bold text-zinc-900 rounded-lg border-2 border-red-500 opacity-50 z-10",
		"dark:bg-black hover:bg-zinc-100 active:bg-zinc-200 disabled:opacity-50 group-hover:text-red-500 group-hover/item:underline",
		"peer-checked:bg-blue-500 peer-focus/input:border-blue-500 group/card peer/toggle",
		"md:w-1/2 max-sm:hidden min-[300px]:p-1 @md:flex-row @max-sm:hidden @container @container/main",
		"has-[>img]:p-0 first:mt-0 last:mb-0 odd:bg-zinc-50 even:bg-white",
		"[&>div]:p-2 [&:hover]:opacity-80 placeholder:text-zinc-400 selection:bg-blue-500/20",
		"ios:pt-4 android:pt-2 web:p-2 portrait:flex-col landscape:flex-row",
		"tint-muted-foreground tint-red-500/50 bg-primary text-primary-foreground border-border",
		"shadow-[0_6px_20px_rgba(20,20,10,0.08)] inset-shadow-[0_1px_0_#ffffff] ring-2 ring-red-500 ring-offset-2 text-shadow-md caret-blue-500",
		"pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)] -translate-x-1/2 rotate-45 scale-105 skew-x-6",
		"grid grid-cols-3 grid-rows-2 col-span-2 row-span-full auto-cols-fr place-items-center",
		"transition-opacity duration-200 ease-in-out delay-75 animate-spin blur-sm brightness-110 backdrop-blur-md",
		"tabular-nums small-caps decoration-2 decoration-red-500 underline-offset-4 line-clamp-2 line-clamp-[12]",
		"aspect-video object-cover object-top overflow-hidden overflow-y-auto whitespace-nowrap truncate",
		"bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 bg-linear-to-b bg-radial",
		"space-y-4 !p-4 p-4!",
	}
	for _, s := range valid {
		if got := UnknownClasses(s); len(got) != 0 {
			t.Errorf("UnknownClasses(%q) = %q, want empty", s, got)
		}
	}

	cases := []struct {
		input string
		want  []string
	}{
		{"flex not-a-class p-4", []string{"not-a-class"}},
		{"bogus:p-4 hover:also-bogus", []string{"bogus:p-4", "hover:also-bogus"}},
		{"w-[max(120px,50%)] max-w-[max(120px,50%)]", []string{"w-[max(120px,50%)]", "max-w-[max(120px,50%)]"}},
		{"bg-brand text-brand-foreground", []string{"bg-brand", "text-brand-foreground"}},
		{"bg-red-999 text-unknown-500", []string{"bg-red-999", "text-unknown-500"}},
		{"p-foo gap-bar rounded-nope", []string{"p-foo", "gap-bar", "rounded-nope"}},
	}
	for _, tc := range cases {
		if got := UnknownClasses(tc.input); !slices.Equal(got, tc.want) {
			t.Errorf("UnknownClasses(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestUnknownClassesWithExtraColors(t *testing.T) {
	extra := map[string]bool{"brand": true, "brand-foreground": true}
	if got := UnknownClassesWithColors("bg-brand text-brand-foreground border-brand/50 bg-other", extra); !slices.Equal(got, []string{"bg-other"}) {
		t.Errorf("got %q, want [bg-other]", got)
	}
}
