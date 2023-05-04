package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

//************************************PRINT WITH ALIGN***************************
func PrintAlign(s, align string, i int) {
	width := Getwidth()
	ascii := strings.Split(s, "\n")
	textWidth := Getmaxlen(ascii)
	toalign := int(math.Ceil(float64((width - textWidth))))
	space := ""
	if s != "\n" {
		if toalign > 1 {
			switch strings.ToLower(align) {
			case "left":
				fmt.Print(s)
			case "right":
				space = strings.Repeat(" ", toalign)
				// fmt.Println(len(ascii))
				fmt.Print(AddSpace(space, ascii))
			case "center":
				space = strings.Repeat(" ", int(math.Ceil(float64(toalign/2))))
				fmt.Print(AddSpace(space, ascii))
			case "justify":
				// fmt.Print(s)
				JustifyContent(i,toalign)
			}
			// fmt.Println(len(space)*2+textWidth == width || len(space)*2+textWidth == width+1 || len(space)*2+textWidth == width-1)
		} else {
			if toalign < 0 {
				Errorstr(nil, "The Word IS TO LONG")
			} else {
				fmt.Print(s)
			}
		}
	} else {
		fmt.Print("\n")
	}
}

//********************************** GET THE WIDTH OF THE TERMINAL ************************************
func Getwidth() int {
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	Errorstr(err, "")
	width, err := strconv.Atoi(strings.Split(strings.ReplaceAll(string(out), "\n", ""), " ")[1])
	Errorstr(err, "")
	return width
}

//*********************************THIS FUNCTION ADD THE NUMBER OF SPACE FOR ALIGN THE TEXT*************
func AddSpace(space string, ascii []string) string {

	for i := 0; i < len(ascii); i++ {
		if ascii[i] != "\n" && ascii[i] != "" {
			ascii[i] = space + ascii[i]
		}

	}
	return strings.Join(ascii, "\n")
}

//***********************************GET MAX LEN OF THE WORD ******************************************
func Getmaxlen(s []string) int {
	max := len(s[0])
	for _, v := range s[1:] {
		if len(v) > max {
			max = len(v)
		}
	}
	return max
}

//**************************************** THE SAME OF GetStrAscii BUT IT A TABLE OF STRING*************
func GetStrAsciiTab(ascii [][][]string) []string {
	tab := []string{}
	for _, v := range ascii {
		str := ""
		if len(v) > 0 {
			t := 0
			for t != 8 {
				for _, j := range v {
					str += j[t]
				}
				str += "\n"
				t++
			}
			tab = append(tab, str)
		} else {
			str += "\n"
			tab = append(tab, str)
		}
	}
	return tab

}

//****************************************SPECIAL FOR JUSTIFY THE CONTENT****************************
func JustifyContent( i ,v int) {
	_str:= os.Args[2]
	str:=strings.Split(_str,`\n`)[i]
	tab:=strings.Split(str," ")
	nbrspace:=len(tab)-1
	if nbrspace>0{
		spacetoddaad:=int(math.Ceil(float64((v/(6*nbrspace)))))
		fmt.Println(spacetoddaad)
		_space:= strings.Repeat(" ", spacetoddaad)
		fmt.Println(v)
		str:=strings.Join(tab,_space)
		Resolve(str,os.Args[3],"")
	}else{
		Resolve(str,os.Args[3],"")
	}
}

//************************************ RESOLVE FOR THE JUSTIFY **************************************
func ResolveJust(){

}
