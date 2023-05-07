package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// ************************************PRINT WITH ALIGN***************************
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
				JustifyContent(ascii, toalign)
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

// ********************************** GET THE WIDTH OF THE TERMINAL ************************************
func Getwidth() int {
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	Errorstr(err, "")
	width, err := strconv.Atoi(strings.Split(strings.ReplaceAll(string(out), "\n", ""), " ")[1])
	Errorstr(err, "")
	return width
}

// *********************************THIS FUNCTION ADD THE NUMBER OF SPACE FOR ALIGN THE TEXT*************
func AddSpace(space string, ascii []string) string {

	for i := 0; i < len(ascii); i++ {
		if ascii[i] != "\n" && ascii[i] != "" {
			ascii[i] = space + ascii[i]
		}

	}
	return strings.Join(ascii, "\n")
}

// ***********************************GET MAX LEN OF THE WORD ******************************************
func Getmaxlen(s []string) int {
	max := len(s[0])
	for _, v := range s[1:] {
		if len(v) > max {
			max = len(v)
		}
	}
	return max
}

// **************************************** THE SAME OF GetStrAscii BUT IT A TABLE OF STRING*************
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

// ****************************************SPECIAL FOR JUSTIFY THE CONTENT****************************
func JustifyContent(ascii []string, v int) {
	tab := []int{}
	tab = Findind(tab, ascii[3], 0)

	if len(tab)>0{
		for i := 0; i < len(ascii); i++ {
			if ascii[i]!=""{
				y:=v
				z:=2
				for y>0{
					for j := 0; j < len(tab); j++ {
						if y<=0{
							break
						}
						// fmt.Println(x)
						ascii[i]=ascii[i][:tab[j]+z*j]+" " +ascii[i][tab[j]+z*j:]
						y--
					}
					z++
				}
			}
		}
	}
	s := strings.Join(ascii, "\n")
	fmt.Println(s)

}

func Findind(tab []int, s string, y int) []int {
	if y >= len(s) {
		return tab
	}
	i := strings.Index(s[y:], "      ")
	if i < 0 {
		return tab
	} else {
		y += i

		if y>0&& i >= 6 && s[i-6:]+s[:i] != "       " && y+8<len(s){
			tab = append(tab, y)
		}
		y += 6
		return Findind(tab, s, y)
	}
}
