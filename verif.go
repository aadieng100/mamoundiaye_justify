package main

import (
	"fmt"
	"os"
	"strings"
)

var AlignFag = []string{"right", "center", "justify", "left"}

//*************Verify if characteres in args[0] are allowed********************
func VerifArg(s string) {
	for _, car := range s {
		if car != 10 && (car < 32 || car > 126) {
			fmt.Println("Only standard text file characteres and '\\n' are permitted.")
			os.Exit(0)
		}
	}
}

//******************** VERIF THE FLAG **********************************************
func VerifFLAG(s string) string{
	options := strings.Split(s, "=")
	if len(options) != 2 || options[0] != "--align" {
		Errorstr(nil, "Usage: go run . [OPTION] [STRING] [BANNER]\n\n  Example: go run . --align=right something standard")
	} else if !CheckAlign(options[1]) {
		Errorstr(nil, "Bad format of align")
	}
	return options[1]
}


//********************* CHECK THE ALIGN********************************************
func CheckAlign(s string) bool{
	for _, v:= range AlignFag {
		if strings.ToLower(s) == v {
			return true
		}
	}
	return false
}

//******************ERROR MANAGE ****************************************************
func Errorstr(err error, er string) {
	if err != nil {
		fmt.Println("\033[31m", err, "\033[0m")
		os.Exit(0)
	} else if er != "" {
		fmt.Println("\033[31m", er, "\033[0m")
		os.Exit(0)
	}
}
