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
	fmt.Println(v)
	tab := []int{0}
	tab = Findind(tab, ascii[3], 0)
	fmt.Println()
	tanshd:=TabAsci(ascii,tab)
	fmt.Println(tanshd[0][2])
	JoinAsci(tanshd,6)
	strings.Join(ascii, "\n")
	// fmt.Println(s)
	// fmt.Println(ss)

}

//************************************ RESOLVE FOR THE JUSTIFY **************************************
func TabAsci(ascii []string, index []int) [][]string{
	tab:=[][]string{}
	for _, v := range ascii {
		if v!=""{
			i:=0
			tabb:=[]string{}
			for _, y := range index {
				if i<len(v){
					tabb = append(tabb, v[i:]+v[:y])
					i=i+6+y
				}
			}
			tab=append(tab, tabb)
		}
	}
	return tab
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
		tab = append(tab, y)
		y += 6
		return Findind(tab, s, y)
	}
}

func JoinAsci(ascittabb [][]string, v int) string{
	for i := 0; i < 8; i++ {
		y:=v
		for y>0{
			for j := 0; j < len(ascittabb[i]); j++ {
				if ascittabb[i][j]!=""{
					if y==0{
						break
					}
					ascittabb[i][j]=ascittabb[i][j]+"  "
					y-=2
					if j==len(ascittabb)-1{
						fmt.Println(ascittabb[i][j])
					}else{
						fmt.Print(ascittabb[i][j])
					}
				}
			}
		}
	}
	tabs:=[]string{}
	for _, v := range ascittabb {
		tabs = append(tabs, strings.Join(v,"      "))
		
	}
	return strings.Join(tabs,"\n")
}