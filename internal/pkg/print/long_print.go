package printlong

import (
	"fmt"
	"time"
)

func Print(s string) {
	for _, r := range s {
		time.Sleep(100 * time.Millisecond)
		fmt.Printf("%c", r)
	}
}

func Println(s string) {
	Print(s + "\n")
}

func Printf(f string, args ...any) {
	s := fmt.Sprintf(f, args...)
	Print(s)
}
