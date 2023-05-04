package main

import (
	"fmt"
	"io/ioutil"
	"strings"
)

//************************** THE RESOLVE FUNCTIOON FOR ASCII ART **************
func Resolve(args, file, align string) {
	if args != "" {
		indexofascii := GetasciiRune(args)
		listOfAsci := GetlistAsciiQrt(file)
		AsciiToprint := GetAscii(indexofascii, listOfAsci)
		if align == "" {
			toprin := GetStrAscii(AsciiToprint)
			fmt.Print(toprin)
		} else {
			toprin := GetStrAsciiTab(AsciiToprint)
			for i, v := range toprin {
				PrintAlign(v, align, i)
			}
		}
	}
}

//***********************************TEST  RUNFTION******************************
func TestF(args, file string) string {
	s := ""
	if args != "" {
		indexofascii := GetasciiRune(args)
		listOfAsci := GetlistAsciiQrt(file)
		AsciiToprint := GetAscii(indexofascii, listOfAsci)
		s = GetStrAscii(AsciiToprint)
	}
	return s
}

//********************* FONCTION FOR TEST ********************************
func GetStrAscii(ascii [][][]string) string {

	str := ""
	for _, v := range ascii {
		if len(v) > 0 {
			t := 0
			for t != 8 {
				for _, j := range v {
					str += j[t]
				}
				str += "\n"
				t++
			}
		} else {
			str += "\n"
		}
	}
	return str
}

//******************* FUNCTION FOR GET ASCII CODE OF WORD******************
func GetasciiRune(str string) [][]int {
	runess := [][]int{}
	word := strings.Split(str, `\n`)
	for i := 0; i < len(word); i++ {
		if i == 0 && word[i] == "" && len(word) > 1 && i+1 < len(word) && word[i+1] == "" {
			continue
		} else {
			indexasci := []int{}
			f := []rune(word[i])
			for i := 0; i < len(f); i++ {
				indexasci = append(indexasci, int(f[i]-32))
			}
			runess = append(runess, indexasci)
		}
	}
	return runess
}

//********************GET LIST OF ASCII ART ********************************
func GetlistAsciiQrt(file string) [][]string {
	data, err := ioutil.ReadFile("files/" + strings.ToLower(file) + ".txt")

	Errorstr(err, "")
	sdd := string(data)
	ttrr := strings.ReplaceAll(sdd, "\r", "")

	_acsiiArts := strings.Split(ttrr[1:], "\n\n")
	acsiiArts := [][]string{}
	for _, v := range _acsiiArts {
		acsiiArts = append(acsiiArts, strings.Split(v, "\n"))
	}
	return acsiiArts

}

//********************GET ASCIIART WHITH RUNE *******************************
func GetAscii(r [][]int, ascii [][]string) [][][]string {
	ToPrint := [][][]string{}
	for _, v := range r {
		a := [][]string{}
		for i := 0; i < len(v); i++ {
			a = append(a, ascii[v[i]])
		}
		ToPrint = append(ToPrint, a)
	}
	return ToPrint
}

func TesTascii(str, file string) string {
	indexofascii := GetasciiRune(str)
	listOfAsci := GetlistAsciiQrt(file)
	AsciiToprint := GetAscii(indexofascii, listOfAsci)
	return GetStrAscii(AsciiToprint)
}

//*****************ERROR MANAGEMENT *******************
func Error(err error) {
	if err != nil {
		panic("ERROR")
	}
}

func verifACSIItest(srt string) bool {
	data, _ := ioutil.ReadFile("test/test.txt")
	result := strings.Split(string(data), "@\n")
	for _, v := range result {
		if v == srt {
			return true
		}
	}
	return false
}
