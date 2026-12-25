//go:build darwin

#include "textflag.h"

// answeryes and answerno are Objective-C method implementations, called
// in the C convention: they return YES or NO in R0 and touch nothing
// else, neither the stack nor Go's runtime, so any thread may call them.
TEXT answeryes<>(SB),NOSPLIT|NOFRAME,$0
	MOVD	$1, R0
	RET

TEXT answerno<>(SB),NOSPLIT|NOFRAME,$0
	MOVD	$0, R0
	RET

GLOBL	·answerYesIMP(SB), RODATA, $8
DATA	·answerYesIMP+0(SB)/8, $answeryes<>(SB)
GLOBL	·answerNoIMP(SB), RODATA, $8
DATA	·answerNoIMP+0(SB)/8, $answerno<>(SB)
