package main

import (
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) > 0 && len(args) <= 3 {
		if len(args) == 1 {
			Resolve(args[0], "standard", "")
		} else if len(args) == 2 {
			Resolve(args[0], args[1], "")
		} else {
			s := VerifFLAG(args[0])
			if s=="justify"{
				str:=strings.Join(strings.Split(strings.Trim(args[1]," ")," ") ,"") 
				Resolve(str, args[2], s)
			}else{
				Resolve(args[1], args[2], s)
			}
		}
	} else {
		Errorstr(nil, "Usage: go run . [OPTION] [STRING] [BANNER] \n \n Example: go run . --align=right something standard")

	}
}
